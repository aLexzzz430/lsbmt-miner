// LSBMT 5M research testnet miner. Explicit foreground use only.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"time"
)

type state struct {
	Last    string
	Pending *Final
	G, S    int
	Closes  int64
	Ticket  string
	Receipt *Receipt
}

func sleep(ctx context.Context, t time.Duration) error {
	if t < 0 {
		t = 0
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(t):
		return nil
	}
}
func (c *Client) next(ctx context.Context, s *state, effort time.Duration) (bool, error) {
	if s.Pending == nil {
		var r Round
		if err := c.call(ctx, "GET", "/v1/rounds/current", nil, &r, false); err != nil {
			return false, err
		}
		if r.Status != "OPEN" || s.Last == r.RoundID {
			return false, sleep(ctx, 4*time.Second)
		}
		if left := c.remain(r.Closes); left < 5*time.Second {
			fmt.Println("剩余时间不足，等待下一轮。")
			return false, sleep(ctx, max(time.Second, left+time.Second))
		}
		q, err := c.fetch(ctx, r)
		if err != nil {
			return false, err
		}
		dur := min(effort, c.remain(r.Closes)-4*time.Second)
		if dur < 100*time.Millisecond {
			return false, sleep(ctx, 3*time.Second)
		}
		fmt.Printf("\n轮次 %s   任务 %s   门槛 %d   搜索时长 %s\n", r.RoundID, q.TaskID, q.P, dur.Round(time.Millisecond))
		best := q.search(ctx, time.Now().Add(dur))
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		_, score := q.verdict(best.g)
		fmt.Printf("本地检查 %d 次   新增组 G=%d   分数 S=%d   正在提交\n", best.tried, best.g, score)
		s.Pending = &Final{r.RoundID, q.TaskID, best.ids}
		s.G, s.S, s.Closes = best.g, score, r.Closes
		s.Receipt = nil
		if err = c.writeState(*s); err != nil {
			return false, err
		}
	}
	var rec Receipt
	var err error
	if s.Ticket == "" {
		body, e := json.Marshal(s.Pending)
		if e != nil {
			return false, e
		}
		err = c.call(ctx, "POST", "/v1/finals", body, &rec, true)
	} else {
		err = c.call(ctx, "GET", "/v1/receipts/"+s.Ticket, nil, &rec, true)
	}
	if err != nil {
		var prob *apiError
		if errors.As(err, &prob) {
			if prob.Code == "LOCKED" && validID.MatchString(prob.Ticket) {
				fmt.Println("本轮已提交，取回原回执。")
				s.Ticket = prob.Ticket
				return false, c.writeState(*s)
			}
			if prob.Code == "CLOSED" || prob.Code == "VOID" || prob.Code == "ROUND_FULL" || (prob.Code == "NOT_FOUND" && c.remain(s.Closes) < -time.Minute) {
				fmt.Println("本轮未取得结算结果", prob.Code)
				s.Last = s.Pending.RoundID
				s.Pending = nil
				s.Ticket = ""
				return false, c.writeState(*s)
			}
		}
		return false, err
	}
	if !validID.MatchString(rec.ID) || rec.RoundID != s.Pending.RoundID || rec.TaskID != s.Pending.TaskID || s.Ticket != "" && s.Ticket != rec.ID {
		return false, errors.New("回执与任务不符")
	}
	if rec.Status == "RECEIVED" {
		if s.Ticket == "" {
			s.Ticket = rec.ID
			if err = c.writeState(*s); err != nil {
				return false, err
			}
			fmt.Printf("收件号 %s   等待结算\n", rec.ID)
		}
		return false, sleep(ctx, max(2*time.Second, min(time.Minute, c.remain(s.Closes)+time.Second)))
	}
	if rec.Status != "SETTLED" && rec.Status != "VOID" {
		return false, errors.New("未知回执状态")
	}
	fmt.Printf("结算 %s %s   G=%d   S=%d   第一=%t   写入=%t\n", rec.Status, rec.Verdict, rec.G, rec.S, rec.First, rec.Applied)
	if rec.Status == "SETTLED" && (rec.G != s.G || rec.S != s.S) {
		fmt.Println("注意：服务器得分和本地记录不同，请保留回执核对。")
	}
	s.Last = s.Pending.RoundID
	s.Pending = nil
	s.Ticket = ""
	s.Receipt = &rec
	if err = c.writeState(*s); err != nil {
		return false, err
	}
	return rec.Status == "SETTLED", nil
}

func run() error {
	runtime.GOMAXPROCS(1)
	single := flag.Bool("once", false, "完成一轮结算后退出")
	effort := flag.Duration("time", 8*time.Second, "每轮本地搜索时长，例如 3s")
	server := flag.String("server", "", "指定同一测试网的 HTTPS 入口，跳过公开目录")
	onlyID := flag.Bool("identity", false, "只输出本机公钥和配置路径")
	showVersion := flag.Bool("version", false, "显示版本")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	if *effort < 100*time.Millisecond || *effort > time.Hour {
		return errors.New("请指定 100ms 到 1h 之间的搜索时间")
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(config, "LSBMT-Miner", network)
	key, err := identity(dir)
	if err != nil {
		return err
	}
	pub := hex.EncodeToString(key.Public().(ed25519.PublicKey))
	if *onlyID {
		fmt.Println(pub)
		fmt.Println(dir)
		return nil
	}
	fmt.Printf("LSBMT Miner v%s  ·  5M 研究测试网  ·  无代币奖励\n", version)
	fmt.Printf("本机身份 %s…   前台单线程   Ctrl+C 停止\n", pub[:16])
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	c := Client{endpoint: embeddedEndpoint, dir: dir, key: key, http: &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if *server != "" {
		c.endpoint = normalize(*server)
		if !validBase(c.endpoint) {
			return errors.New("请使用 HTTPS 根地址")
		}
	} else {
		if err = c.discover(ctx); err != nil {
			fmt.Println("公开目录暂不可用，尝试发布时的入口。")
		}
	}
	fmt.Println("网络入口", c.endpoint)
	s, err := c.loadState()
	if err != nil {
		return err
	}
	fails := 0
	for ctx.Err() == nil {
		done, e := c.next(ctx, &s, *effort)
		if ctx.Err() != nil {
			break
		}
		if e != nil {
			fails++
			wait := time.Duration(1<<min(fails, 5)) * time.Second
			fmt.Printf("连接或任务错误 %v，%s 后重试\n", e, wait)
			if *server == "" && fails%3 == 0 {
				prev := c.endpoint
				if c.discover(ctx) == nil && prev != c.endpoint {
					fmt.Println("入口更新", c.endpoint)
				}
			}
			sleep(ctx, wait)
			continue
		}
		fails = 0
		if done && *single {
			return nil
		}
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
