# EmbedStock

面向嵌入式工程师的个人本地器件仓管系统。无需云服务。

## Windows 快速开始

从 GitHub Actions 成功构建的 Windows artifact 下载并解压，运行 embedstock.exe，浏览器打开 http://127.0.0.1:8080 。

创建收纳盒（例如 A01），快速录入物品（每行一个），随后按名称、型号、分类、标签或位置搜索。数量可以暂不填写。

## AI 协作

在 AI 协作页面下载 JSON 任务包，交给 AI 补充资料，再导入预览并确认。保留 id 和 name；只填充空白字段，不修改库存数量或位置。不要编造未知参数。

## 局域网访问（可信网络）

PowerShell：

```powershell
$env:EMBEDSTOCK_PASSWORD = 'replace-with-your-own-long-password'
.\embedstock.exe -bind 0.0.0.0
```

手机连接同一网络，打开 http://电脑局域网IP:8080 ，用户名 embedstock，密码为环境变量设置值。仅允许可信私有网络访问；HTTP 不加密，不要映射公网端口。默认本机模式无需密码。

## 备份与恢复

点击备份数据库下载一致性 SQLite 快照。恢复前关闭程序，将原数据库和相关文件移至安全目录，再执行：

```powershell
.\embedstock.exe -restore "D:\backup\EmbedStock.db"
```

恢复拒绝覆盖已有数据库。默认数据目录为 exe 所在目录下的 data，可用 -data 指定其他目录。若检测到旧版 AppData 库存且便携目录没有数据库，程序会停止并提示迁移命令，避免误以为库存丢失。迁移保留原数据库。请将程序放在可写目录。

## 源码构建

Go 1.23、Node.js 22：

```sh
cd frontend
npm install
npm run build
cd ..
go mod tidy
go test ./...
go build -o dist/ ./cmd/embedstock
```

当前功能分支仍在验收，未发布正式 V1.0。
