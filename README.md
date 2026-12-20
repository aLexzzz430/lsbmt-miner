# LSBMT Miner · 27B Genesis

**[Try one round in your browser · Genesis 100](https://instructors-vegetables-formats-held.trycloudflare.com/weighthub/#github)** · [浏览器直接参与，无需下载](https://instructors-vegetables-formats-held.trycloudflare.com/weighthub/#github)

Can you find a patch that preserves the model's existing mathematical relations and adds a new one? Choose **Mine weights**, **Merge patches** or **Repair conflicts** in WeightHub. Click Start to run one CPU worker. A qualifying solution is submitted automatically. Rounds last 60 seconds. No registration, API key, GPU or model download.

The first 100 non-operator signing identities with a qualifying solution get a Genesis number. You can qualify without winning. The leaderboard tracks accepted versions and how many of your changed positions have survived later edits. Identities can be generated freely, so the count is not a head count.

This is an experiment on 32 output weights per round. We have not demonstrated language ability. There are no tokens or payments. The browser stores your signing identity locally. The temporary host may change. The [network directory](network.json) lists the current endpoint. Append `/weighthub/` to open the browser client. Never paste a CLI identity seed into a website.

[中文参与指南](#中文参与指南) · [Download / 下载](https://github.com/aLexzzz430/lsbmt-miner/releases/latest) · [Report a run / 反馈一轮结果](https://github.com/aLexzzz430/lsbmt-miner/issues)

**Can a local weight change make an output preference stable across a continuous range of channel mixtures?** The 27B network opens one block of 32 output weights at a time. The initial model was selected from a 270-billion-entry public pool. There are no pretrained weights or language examples in the search.

The previous 5M network has closed. Use **v0.2.0** to opt into the separate `lsbmt-27b-01` network. Old clients do not switch automatically. Keep the old directory if you need its local state.

[Genesis manifest](genesis.json) · [Network endpoint](network.json) · [Protocol](PROTOCOL.md)

### Try one live round

LSBMT is a volunteer computing experiment on the output layer of a 27B-parameter Transformer. The MIT-licensed Go client gets a public pool and an integer puzzle, searches locally and sends its best 32 indices. No GPU, model download, sign-up or API key. Participation uses CPU time and network traffic. There are no tokens or payments.

Download and extract a [release archive](https://github.com/aLexzzz430/lsbmt-miner/releases/latest). In the folder containing the executable, run the command for your system.

| Platform | File suffix | Run once |
|---|---|---|
| Windows x64 | `windows-amd64.zip` | `.\lsbmt-miner.exe -once` in PowerShell |
| macOS | `darwin-arm64.zip` (Apple Silicon) or `darwin-amd64.zip` (Intel) | `./lsbmt-miner -once` |
| Linux | `linux-amd64.tar.gz` or `linux-arm64.tar.gz` | `./lsbmt-miner -once` |

The archives are unsigned. To build from source, use Go 1.22+ and run `go build -o lsbmt-miner .` on macOS/Linux or `go build -o lsbmt-miner.exe .` on Windows. The client uses only the Go standard library.

- By default, one CPU thread searches for up to 8 seconds per 60-second round. With `-once` the program exits after a settled receipt. Without it, the program keeps joining rounds. Ctrl+C stops it. The [temporary endpoint](network.json) can go offline and the client retries.
- The console is in Chinese. `SETTLED` confirms completion. `NO_GAIN` means zero additional groups. `写入=true` means the operator reports a model update. [Tell us how it went](https://github.com/aLexzzz430/lsbmt-miner/issues) with just your OS, architecture, round and verdict.
- The client creates a local identity. Keep `identity.seed` and `state.json` private. The server receives a public key, signature, timestamp, round and task IDs, and final indices. Submissions under one key are linkable. The server and tunnel provider can see your IP address.
- The operator manages the model privately. The public score measures satisfaction of mathematical constraints. Whether these gains translate into better language ability is an open research question.

### What the score measures

We sample 64 pairs of feed-forward output directions in each of 36 layers. The initial output winner for the first direction is derived from the weights. A group passes when that winner stays ahead of all 255 competitors while the second direction varies between −1/4 and +1/4 of its nominal contribution. We protect the original center and every previously completed group. V0 passed 910 out of 2,304 groups. These are algebraic contributions through the residual stream. The certificate does not establish that a prompt activates those directions, or that the model understands language. The remaining weights stay frozen.

### Check the pool and historical example offline

Run `go test ./...` to check the public pool mapping and a **historical 5M** scoring fixture. The fixture is not a 27B result.

From a source checkout run `go test -run TestPublishedExample -v .` to verify the reference histogram and [11 published combinations](testdata/vectors.json) without contacting the testnet. The score S saturates at 255. Compare G, the number of fully satisfied new groups, on the **same task**. For live search strategies see [search.go](search.go) and for exact scoring see [task.go](task.go).

## 中文参与指南

**[在 WeightHub 试一轮](https://instructors-vegetables-formats-held.trycloudflare.com/weighthub/#github)**。选择挖掘权重、合并补丁或修复冲突，点击开始。浏览器用一个 CPU 线程搜索，找到达标解后自动提交。每轮 60 秒，不用注册、申请 API Key 或下载模型。

最先提交合格解的 100 个外部签名身份将获得创世编号。项目矿工单列，无需赢得当轮即可获得编号。可在“我的贡献”查看录取版本和仍保留的权重位置。身份数不能当作人数。项目只衡量指定的数学关系，尚未证明语言能力，没有代币和报酬。浏览器身份保存在当前站点，临时地址可能变化，请勿把客户端私钥粘贴到网页。

**27B 创世池 · 免注册 · 本地 CPU 搜索 · MIT**

5M 测试网已关闭。请下载 v0.2.0，主动加入新网络 `lsbmt-27b-01`。两条网络的状态目录独立。创世模型含 270 亿个随机权重，使用 2700 亿个公共候选地址。按需取题，无需下载模型或完整候选池。

初期只开放输出层。我们在每层取 64 对 FFN 通道，考察它们通过残差路径对读出的直接贡献。V0 在 2,304 组中有 910 组能保持固定输出偏好。数学题保护旧关系并寻找新关系。这不能证明语言能力提升。完整模型、初始编号和版本历史由项目方管理。

第一次建议只跑一轮。在解压目录里，Windows 用 PowerShell 执行 `.\lsbmt-miner.exe -once`，macOS 和 Linux 执行 `./lsbmt-miner -once`。看到 `SETTLED` 就完成了，`NO_GAIN` 也说明成功收到了回执。

下载后解压，运行客户端即可。首次启动会生成本机身份，自动连接网络、领取一道数学题、寻找 32 个权重编号的组合并提交本轮最佳解。客户端会等到结算后继续下一轮。

[下载发行版](https://github.com/aLexzzz430/lsbmt-miner/releases/latest) · [查看当前 HTTPS 入口](network.json) · [接口与算分规则](PROTOCOL.md)

这是研究实验。参与消耗本机 CPU 和网络流量，不发放代币，不承诺收益。任务是在27B Transformer 输出层上寻找改进。模型由项目方私有管理。题内排名衡量约定数学条件的覆盖量，不能据此认定通用智能增长。

## 选择平台

| 系统 | 下载 | 解压后启动 |
|---|---|---|
| Windows x64 | [ZIP](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.2.0/lsbmt-miner-windows-amd64.zip) | 打开 lsbmt-miner.exe |
| macOS Apple Silicon | [ZIP](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.2.0/lsbmt-miner-darwin-arm64.zip) | 在解压目录的终端运行 `./lsbmt-miner` |
| macOS Intel | [ZIP](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.2.0/lsbmt-miner-darwin-amd64.zip) | `./lsbmt-miner` |
| Linux x64 | [TAR.GZ](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.2.0/lsbmt-miner-linux-amd64.tar.gz) | `./lsbmt-miner` |
| Linux ARM64 | [TAR.GZ](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.2.0/lsbmt-miner-linux-arm64.tar.gz) | `./lsbmt-miner` |

发行包未经平台开发者签名或公证，系统可能阻止打开。也可以审阅代码后自行构建。无需安装 Python、下载完整模型或申请平台凭据。

## 运行方式

默认前台运行，搜索使用一个 CPU 线程，每轮约 8 秒，剩余时间等结算。按 Ctrl+C 即可停止。不会安装后台服务、开机启动或自动执行远程代码。

```sh
./lsbmt-miner
./lsbmt-miner -once
./lsbmt-miner -time 20s
./lsbmt-miner -identity
./lsbmt-miner -version
```

- `-once` 在完成一轮结算后退出。若上一轮已提交但未取回结果，会先恢复它。
- `-time` 调整每轮的计算时长，客户端会为发送留出时间。加入过晚时会等下一轮。
- `-identity` 只显示公钥和配置目录。首次执行也会生成身份。
- `-server` 可指定同一网络的 HTTPS 根地址。通常无需设置。

启动时读取本仓库 main 分支的 network.json。目录暂时不可用时尝试编译时的入口。连续连接失败后会重新查询目录。当前使用临时 HTTPS 隧道，主机离线、隧道停止或更换地址时可能暂停服务。网络错误时客户端会等待并重试。

## 身份与数据

默认配置目录在系统用户配置目录下的 `LSBMT-Miner/lsbmt-27b-01/`。macOS 通常位于 ~/Library/Application Support，Windows 位于 %AppData%，Linux 通常位于 ~/.config。

- identity.seed 是本机身份的私钥种子。不要上传或分享。重启会复用它，删除后无法查原身份的回执。
- state.json 用来恢复待提交组合和上次回执。建议同一目录只运行一个客户端。
- 项目方接收公钥、签名、时间、轮次、题号和最终编号，记录结算。公钥能够关联同一身份的多轮提交。服务和隧道提供方可以看到连接来源，服务按来源限流。公开目录请求会连接 GitHub。
- 一份身份每轮只交一个组合。相同组合重传取回原回执。即使没有找到达标解，也会提交本轮最佳组合，可能收到 NO_GAIN。只有 applied 为真才表示项目方确认写入。

## 构建与开发

使用 Go 1.22 或更高版本。客户端只使用 Go 标准库。

```sh
go test ./...
go build -trimpath -o lsbmt-miner .
```

在 macOS 或 Linux 上执行 `./build.sh` 可生成五种发行包，需要 Go、zip 和 tar。修改 search.go 可以实现其他搜索策略。task.go 负责精确整数评分。testdata 中的历史样题不接收提交，测试会检查参考直方图和 11 份向量。

欢迎用自己的算法参赛。请勿伪造他人身份、绕过限流或向收件服务发送中间尝试。
