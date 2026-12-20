# EmbedStock

面向嵌入式工程师的个人本地器件仓管系统。无需云服务。

## Windows 快速开始

解压到可写目录，双击 embedstock.exe。Windows 无参数启动会自动打开浏览器，也可手动打开 http://127.0.0.1:8080 。使用期间保持程序窗口开启，按 Ctrl+C 停止。升级前先下载备份，关闭旧程序，再替换原目录的 exe，保留 data 目录。

首次使用点“创建并录入物品”，给收纳盒编号（例如 A01）。每行一个名称，单行可直接填数量，留空表示有库存。按 Ctrl+K 搜索名称、型号、分类、标签或位置。点物品名可编辑资料和数量，点双向箭头转移全部或部分库存。

在“收纳位置”点二维码图标，填写手机能访问的服务地址，下载 PNG 后先试扫再打印。默认本机地址只能在本机访问。开启局域网访问后，使用例如 http://192.168.1.10:8080 的实际电脑地址。地址变更需重印标签，修改收纳盒编号不影响链接。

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
npm run typecheck
npm run build
cd ..
go mod tidy
go test ./...
go build -o dist/ ./cmd/embedstock
```

当前功能分支仍在验收，未发布正式 V1.0。
