@echo off
setlocal
chcp 65001 >nul
cd /d "%~dp0"
echo 请先关闭正在运行的 EmbedStock，并让手机与电脑连接同一可信的私人网络。
echo 本模式使用未加密的 HTTP。不要在公共 Wi-Fi 上使用，不要映射公网端口。
choice /C YN /N /M "确认开启手机访问？[Y/N] "
if not "%errorlevel%"=="1" exit /b
powershell.exe -NoProfile -Command ^
  "$ErrorActionPreference='Stop';" ^
  "$ips=@(Get-NetIPConfiguration | Where-Object { $_.NetProfile.NetworkCategory -eq 'Private' } | ForEach-Object { $_.IPv4Address.IPAddress } | Where-Object { $_ -match '^(10\.|192\.168\.|172\.(1[6-9]|2[0-9]|3[01])\.)' });" ^
  "if (!$ips.Count) { throw '未找到专用网络的局域网地址。请检查 Windows 网络配置。' };" ^
  "for ($i=0; $i -lt $ips.Count; $i++) { Write-Host ($i+1) $ips[$i] };" ^
  "$n=1; if ($ips.Count -gt 1) { $n=[int](Read-Host '请输入与手机同网段的地址序号') };" ^
  "if ($n -lt 1 -or $n -gt $ips.Count) { throw '无效的序号' };" ^
  "$ip=$ips[$n-1]; $bytes=New-Object byte[] 9; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes);" ^
  "$env:EMBEDSTOCK_PASSWORD=[BitConverter]::ToString($bytes).Replace('-','').ToLowerInvariant();" ^
  "Write-Host ('手机和电脑访问 http://'+$ip+':8080'); Write-Host '用户名 embedstock'; Write-Host '本次密码' $env:EMBEDSTOCK_PASSWORD;" ^
  "Write-Host '按 Ctrl+C 停止。再次启动会生成新密码。'; & .\embedstock.exe -interactive -bind $ip"
pause
