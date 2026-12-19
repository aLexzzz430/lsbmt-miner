# LSBMT 5M 测试网接口

本网络的标识为 `lsbmt-5m-01`。公开题目沿用 LSBMT/0.1-draft 的 IDX32-I64 数据格式。外部接入使用本机签名身份。无需注册、预先绑定席位或申请 API Key。

## 发现与轮次

客户端从 [network.json](https://raw.githubusercontent.com/aLexzzz430/lsbmt-miner/main/network.json) 读取 endpoint。以下路径均相对该 HTTPS 根地址。只有收件与查回执需要签名。

| 方法 | 路径 | 数据 |
|---|---|---|
| GET | /v1/rounds/current | 轮次目录、时间和任务描述，暂时无题时 204 |
| GET | /v1/tasks/{task_id} | 本轮整数条件、参考编号、门槛 |
| GET | /files/{pool_id}.json | 公开池片段，地址取自目录的 pool 字段 |
| POST | /v1/finals | 本轮唯一最终解，首次收件 202，重传 200 |
| GET | /v1/receipts/{receipt_id} | 该身份自己的回执 |
| GET | /v1/status | 当前模型版本、上一轮收件总数和轮次 |

同一轮针对一个冻结的父版本开放一道题。所有客户端独立计算。窗口通常为 60 秒。使用 UTC 毫秒时间戳，开始时刻可收件，截止时刻不再收新解。不要根据上轮题号自行猜测下轮任务。

## 本地评分

按 slots 取 pool.groups 的局部行，anchor 和 ids 均含 32 个 0 至 255 的整数。索引从 0 开始。对于每个位置，取候选池值减参考池值。将 32 个差的正部与 32 个差的负部绝对值依次拼成非负 64 维向量 u。

1. 绝对值之和大于 budget，结果为 DOMAIN。
2. 每条条件的第一个元素是十进制偏置字符串，之后是 64 个整数。偏置加上其余元素与 u 的点积必须严格为正。protect 中有任何一行未通过即为 PROTECTED。
3. gain_groups 中每一组的所有条件都通过才计 1 组。完整新增组数为 G。
4. hist 的参考集合包含原组合和单点替换中通过预算及保护条件的所有组合。按编号计数。计算 `S = floor(255 × sum(hist[0:G]) / sum(hist))`，切片不含 G。分数范围 0 至 255。
5. G 为 0 时判为 NO_GAIN。G 大于 0 但 S 小于 P 时为 BELOW_P，其他达标者为 QUALIFIED。先按 G 降序，再按 ids 字典序升序。完全相同的冠军组合并列，模型只写一次。

精确评分使用整数，搜索提议可以使用浮点运算。testdata 中的示例采用 P = 230。参考分布为 30、7、3，其余为 0。新增 8 组和 48 组都得到 S = 255，后者排名更高。

## 签名与提交

用本机生成的 Ed25519 密钥签名。请求路径只包含 path，区分大小写，无查询字符串。签名输入为以下四段 UTF-8 文本逐段以单个 LF 结尾，后接原始请求体字节。GET 请求体为空。不要把私钥放进请求。

```text
lsbmt-5m-01\n
POST\n
/v1/finals\n
<十位 Unix 秒时间戳>\n
<UTF-8 JSON 原始字节>
```

上面的反斜线 n 代表一个换行字节。实际拼接方式为 `network + "\n" + method + "\n" + path + "\n" + timestamp + "\n" + body`。当前接受服务端时间前后 300 秒内的签名。

| 请求头 | 值 |
|---|---|
| X-LSBMT-Key | 32 字节公钥的小写十六进制文本 |
| X-LSBMT-Time | Unix 秒时间戳，十进制 |
| X-LSBMT-Signature | 64 字节签名的小写十六进制文本 |
| Content-Type | POST 时为 application/json，不压缩请求体 |

POST JSON 只有 round_id、task_id 和 ids，见 [示例](testdata/submission.json)。以实际轮次和本地算出的组合替换示例。请求体上限 2 KiB。GET 回执时将签名中的方法改为 GET，路径换成实际回执路径。不要向第三方镜像发送有身份的请求。

## 结算与重连

收件后身份在该轮锁定，截止前只返回 RECEIVED。相同题号和编号的重传不重复评分，改变候选会收到 409 LOCKED。可用返回的 receipt_id 取原回执。SETTLED 时检查 verdict、ranked_first 和 applied。VOID 表示未写入。只有已提交的有效候选参与排名，项目方私有管理模型，外部无法据此独立确认权重已写入。

401 时检查本机时钟和身份。404 可能是题目过期或回执不属于本身份。409 CLOSED 表示超过窗口。422 表示提交字段有误。429 表示当前来源过于频繁或本轮收件达到上限。请等待再试。当前最多每轮 512 份，按身份去重。参与者可以自由生成密钥，因此不保证一人只有一个身份。

本服务为实验测试网。公开题包通常只保留近期轮次。服务停机、调整门槛或更换入口均可能发生。
