@echo off
echo 2ip.io → exit node
curl -4 2ip.io
echo.
echo ifconfig.me → VLESS
curl -4 ifconfig.me
echo.
echo icanhazip.com → direct
curl -4 icanhazip.com
echo.
echo theuselessweb.com → block
curl -4 theuselessweb.com
echo.
