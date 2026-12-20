package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const network = "lsbmt-27b-01"
const directory = "https://raw.githubusercontent.com/aLexzzz430/lsbmt-miner/main/network.json"
const version = "0.2.0"

var embeddedEndpoint = "https://instructors-vegetables-formats-held.trycloudflare.com"
var validID = regexp.MustCompile("^[A-Za-z0-9._~-]{1,100}$")

type Round struct {
	RoundID string `json:"round_id"`
	Mode    string
	Status  string
	Closes  int64 `json:"closes_ms"`
	Tasks   []struct {
		ID      string `json:"task_id"`
		Task    string
		Pool    string
		Profile string
		PoolID  string `json:"pool_id"`
	}
}
type Final struct {
	RoundID string `json:"round_id"`
	TaskID  string `json:"task_id"`
	IDs     IDs    `json:"ids"`
}
type Receipt struct {
	ID      string `json:"receipt_id"`
	Status  string
	RoundID string `json:"round_id"`
	TaskID  string `json:"task_id"`
	Verdict string
	G, S    int
	Applied bool
	First   bool `json:"ranked_first"`
}
type apiError struct {
	Status int
	Code   string
	Ticket string `json:"receipt_id"`
}

func (e *apiError) Error() string { return fmt.Sprintf("HTTP %d %s", e.Status, e.Code) }

type Client struct {
	endpoint string
	http     *http.Client
	key      ed25519.PrivateKey
	dir      string
	skew     time.Duration
}

func identity(dir string) (ed25519.PrivateKey, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	file := filepath.Join(dir, "identity.seed")
	seed, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		_, private, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			return nil, e
		}
		seed = private.Seed()
		f, e := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if e != nil {
			return nil, e
		}
		if _, e = f.Write(seed); e != nil {
			f.Close()
			return nil, e
		}
		if e = f.Close(); e != nil {
			return nil, e
		}
	} else if err != nil {
		return nil, err
	}
	if len(seed) != ed25519.SeedSize {
		return nil, errors.New("identity.seed 长度异常，请恢复本地备份")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
func validBase(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.User == nil && u.Hostname() != "" && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}
func (c *Client) discover(ctx context.Context) error {
	t, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(t, "GET", directory, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("目录 HTTP %d", resp.StatusCode)
	}
	var d struct {
		Network  string
		Endpoint string
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&d); err != nil {
		return err
	}
	if d.Network != network || !validBase(d.Endpoint) {
		return errors.New("目录内容不符")
	}
	c.endpoint = d.Endpoint
	return nil
}
func (c *Client) call(ctx context.Context, method, path string, body []byte, out any, auth bool) error {
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "LSBMT-Miner/"+version)
	req.Header.Set("Accept", "application/json")
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		ts := strconv.FormatInt(time.Now().Add(c.skew).Unix(), 10)
		msg := append([]byte(network+"\n"+method+"\n"+path+"\n"+ts+"\n"), body...)
		sig := ed25519.Sign(c.key, msg)
		req.Header.Set("X-LSBMT-Key", hex.EncodeToString(c.key.Public().(ed25519.PublicKey)))
		req.Header.Set("X-LSBMT-Signature", hex.EncodeToString(sig))
		req.Header.Set("X-LSBMT-Time", ts)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if clock, e := http.ParseTime(res.Header.Get("Date")); e == nil {
		c.skew = time.Until(clock)
	}
	if res.StatusCode == 204 {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != 200 && res.StatusCode != 202 {
		var problem apiError
		_ = json.Unmarshal(raw, &problem)
		problem.Status = res.StatusCode
		return &problem
	}
	if err = json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("接口返回格式不符 %s: %w", path, err)
	}
	return nil
}
func (c *Client) remain(close int64) time.Duration {
	return time.Until(time.UnixMilli(close).Add(-c.skew))
}
func (c *Client) fetch(ctx context.Context, rd Round) (*Problem, error) {
	if !strings.HasPrefix(rd.RoundID, network+"-R") || rd.Mode != "live" || len(rd.Tasks) == 0 || !validID.MatchString(rd.RoundID) {
		return nil, errors.New("无有效题目")
	}
	e := rd.Tasks[0]
	if !validID.MatchString(e.ID) || !validID.MatchString(e.PoolID) || e.Task != "/v1/tasks/"+e.ID || e.Pool != "/files/"+e.PoolID+".json" {
		return nil, errors.New("任务地址与本网络格式不符")
	}
	var t Task
	var p Pool
	if err := c.call(ctx, "GET", e.Task, nil, &t, false); err != nil {
		return nil, err
	}
	if err := c.call(ctx, "GET", e.Pool, nil, &p, false); err != nil {
		return nil, err
	}
	if t.Network != network || t.Objective != "residual-pair-v1" || p.PoolID != e.PoolID || t.TaskID != e.ID || t.RoundID != rd.RoundID || t.Mode != "live" {
		return nil, errors.New("轮次与任务不匹配")
	}
	if err := checkGenesisPool(&p); err != nil {
		return nil, err
	}
	return compile(&t, &p)
}
func (c *Client) writeState(s state) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	p := filepath.Join(c.dir, "state.json")
	tmp, err := os.CreateTemp(c.dir, ".state-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}
func (c *Client) loadState() (state, error) {
	var s state
	raw, err := os.ReadFile(filepath.Join(c.dir, "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err = json.Unmarshal(raw, &s); err != nil {
		return s, err
	}
	if s.Ticket != "" && !validID.MatchString(s.Ticket) {
		return s, errors.New("invalid saved receipt")
	}
	return s, nil
}
func normalize(s string) string { return strings.TrimRight(strings.TrimSpace(s), "/") }
