# LSBMT Miner

**5M 开放测试网 · 免注册 · 本地 CPU 搜索 · MIT**

下载后解压，运行客户端即可。首次启动会生成本机身份，自动连接测试网、领取一道数学题、寻找 32 个权重编号的组合并提交本轮最佳解。客户端会等到结算后继续下一轮。

[下载发行版](https://github.com/aLexzzz430/lsbmt-miner/releases/latest) · [查看当前 HTTPS 入口](network.json) · [接口与算分规则](PROTOCOL.md)

这是研究实验。参与消耗本机 CPU 和网络流量，不发放代币，不承诺收益。任务是在固定的 5M Transformer 输出层上寻找改进。模型由项目方私有管理。题内排名衡量约定数学条件的覆盖量，不能据此认定通用智能增长。

## 选择平台

| 系统 | 下载 | 解压后启动 |
|---|---|---|
| Windows x64 | [ZIP](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.1.0/lsbmt-miner-windows-amd64.zip) | 打开 lsbmt-miner.exe |
| macOS Apple Silicon | [ZIP](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.1.0/lsbmt-miner-darwin-arm64.zip) | 在解压目录的终端运行 `./lsbmt-miner` |
| macOS Intel | [ZIP](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.1.0/lsbmt-miner-darwin-amd64.zip) | `./lsbmt-miner` |
| Linux x64 | [TAR.GZ](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.1.0/lsbmt-miner-linux-amd64.tar.gz) | `./lsbmt-miner` |
| Linux ARM64 | [TAR.GZ](https://github.com/aLexzzz430/lsbmt-miner/releases/download/v0.1.0/lsbmt-miner-linux-arm64.tar.gz) | `./lsbmt-miner` |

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
- `-server` 可指定同一测试网的 HTTPS 根地址。通常无需设置。

启动时读取本仓库 main 分支的 network.json。目录暂时不可用时尝试编译时的入口。连续连接失败后会重新查询目录。当前使用临时 HTTPS 隧道，主机离线、隧道停止或更换地址时可能暂停服务。网络错误时客户端会等待并重试。

## 身份与数据

默认配置目录在系统用户配置目录下的 `LSBMT-Miner/lsbmt-5m-01/`。macOS 通常位于 ~/Library/Application Support，Windows 位于 %AppData%，Linux 通常位于 ~/.config。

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
