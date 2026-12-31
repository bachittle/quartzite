# Builds the Windows download into dist/: the program, and the app around it.
#
#   powershell -File scripts/build-windows.ps1 v0.1.0
#
# It needs Windows and Go. The C# compiler is the one that comes with Windows.
param([Parameter(Mandatory)][ValidatePattern('^v\d')][string]$Version)
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
$dir = Join-Path $PWD 'dist\windows'
Remove-Item -Recurse -Force $dir, dist\quartzite_windows_amd64.zip -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$dir\bin" | Out-Null

$env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = 'amd64'
go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$Version" -o "$dir\bin\quartzite.exe" ./cmd/quartzite
if ($LASTEXITCODE) { exit 1 }

# The window is Microsoft's WebView2. Exactly this package, or nothing.
$package = '1.0.4443.33'
$hash = 'A570CB0767DB31C525040C4F889AA32CEDBD71FF92D5FC2E0E98B85F9530D44B'
$tmp = Join-Path ([IO.Path]::GetTempPath()) "webview2-$package"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue; New-Item -ItemType Directory $tmp | Out-Null
$ProgressPreference = 'SilentlyContinue'
Invoke-WebRequest -UseBasicParsing "https://www.nuget.org/api/v2/package/Microsoft.Web.WebView2/$package" -OutFile "$tmp\p.zip"
if ((Get-FileHash "$tmp\p.zip" -Algorithm SHA256).Hash -ne $hash) { throw 'the WebView2 package is not the expected one' }
Expand-Archive "$tmp\p.zip" "$tmp\p"
Copy-Item "$tmp\p\lib\net462\Microsoft.Web.WebView2.Core.dll", "$tmp\p\lib\net462\Microsoft.Web.WebView2.WinForms.dll", "$tmp\p\runtimes\win-x64\native\WebView2Loader.dll" $dir
Copy-Item "$tmp\p\LICENSE.txt" "$dir\LICENSE-WebView2.txt"

$refs = 'System.dll', 'System.Core.dll', 'System.Drawing.dll', 'System.Windows.Forms.dll', 'System.Net.Http.dll', 'System.Web.Extensions.dll', "$dir\Microsoft.Web.WebView2.Core.dll", "$dir\Microsoft.Web.WebView2.WinForms.dll" | ForEach-Object { "/r:$_" }
& "$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319\csc.exe" /nologo /warnaserror+ /target:winexe /platform:x64 /optimize+ "/win32icon:windows\quartzite.ico" "/out:$dir\Quartzite.exe" @refs windows\app.cs windows\folder.cs
if ($LASTEXITCODE) { exit 1 }
Copy-Item windows\Quartzite.exe.config, LICENSE, README.md $dir
Set-Content "$dir\version.txt" $Version
Compress-Archive "$dir\*" dist\quartzite_windows_amd64.zip
Remove-Item -Recurse -Force $dir
Get-Item dist\quartzite_windows_amd64.zip
