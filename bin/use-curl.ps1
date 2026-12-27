# 在 PowerShell 里让 curl 指向真正的 curl.exe（仅当前窗口生效）。
# 用法： . D:\dev\projects\shorturl\bin\use-curl.ps1
Remove-Item Alias:curl -Force -ErrorAction SilentlyContinue
if (-not (Test-Path (Join-Path $env:SystemRoot 'System32\curl.exe'))) {
    Write-Warning 'curl.exe not found in System32'
}
Write-Host 'curl 现在指向 C:\Windows\System32\curl.exe（仅本窗口生效）'
