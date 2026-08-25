基于 Go 实现的 PotLine 项目，一款电解铝槽列协同控制服务，协调电流、加料、换极、效应处置与烟气捕集。

服务默认监听 `127.0.0.1:21222`，数据写入 `POTLINE_DATA_DIR` 指定的本地目录。

离线构建使用 `go build -mod=vendor ./...`，启动后可访问 `/line`、`/feeding`、`/anodes` 和 `/effects`。
