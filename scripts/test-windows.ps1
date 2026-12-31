# Installs dist\quartzite_windows_amd64.zip the way a new user would, with an
# empty home folder, and checks that the app and the program run. Build it first
# with scripts/build-windows.ps1. It adds icons and a PATH entry for the current
# user, so it is meant for a machine that is thrown away afterwards.
param([Parameter(Mandatory)][string]$Version, [string]$Pictures = 'pictures')
$ErrorActionPreference = 'Stop'
$dist = (Resolve-Path "$PSScriptRoot\..\dist").Path
$Pictures = (New-Item -ItemType Directory -Force $Pictures).FullName
$me = Join-Path ([IO.Path]::GetTempPath()) "quartzite-test-$(Get-Random)"
New-Item -ItemType Directory "$me\from", "$me\local", "$me\notes" | Out-Null
$env:USERPROFILE = $me; $env:LOCALAPPDATA = "$me\local"; $env:QUARTZITE_FROM = "$me\from"; $env:QUARTZITE_ADDR = '127.0.0.1:5093'
$app = "$me\local\Programs\Quartzite"
function Check($what, $ok) { if (-not $ok) { throw "FAIL: $what" }; "ok: $what" }
function Shown($name) { # opens the app, and returns what it showed
  $p = Start-Process "$app\Quartzite.exe" -ArgumentList '--check', "$Pictures\$name.png" -PassThru
  if (-not $p.WaitForExit(60000)) { $p.Kill(); throw "FAIL: the app did not finish ($name)" }
  Get-Content -Raw -Encoding UTF8 "$Pictures\$name.png.txt"
}

$zip = 'quartzite_windows_amd64.zip'
Copy-Item "$dist\$zip" "$me\from"
Set-Content "$me\from\checksums.txt" "$((Get-FileHash "$dist\$zip").Hash.ToLower())  $zip"
Invoke-Expression (Get-Content -Raw "$PSScriptRoot\..\install.ps1")
Check 'the program says its version' ((& "$app\bin\quartzite.exe" -version) -like "quartzite $Version (*")

$s = Shown 'first'
Check 'the app shows the page' ($s -match 'Quartzite' -and $s -match 'Welcome')
Check 'the app offers to choose notes' ($s -match 'button: Notes folder')
Check 'the store is in the home folder' (Test-Path "$me\quartzite-store\welcome*")
Check 'the program ended with the app' (-not (Get-Process quartzite -ErrorAction SilentlyContinue | Where-Object { $_.Path -like "$app*" }))

Set-Content "$me\notes\first.md" 'A note about [[Welcome]].'
Set-Content "$me\local\Quartzite\app.json" (@{ notes = "$me\notes" } | ConvertTo-Json)
$s = Shown 'notes'
Check 'the app reads the notes' ($s -match 'button: Notes: notes' -and $s -match 'first')
Check 'nothing was written to the notes' (@(Get-ChildItem "$me\notes").Count -eq 1)

$p = Start-Process "$app\bin\quartzite.exe" -PassThru -WindowStyle Hidden # as in a terminal
for ($i = 0; $i -lt 50; $i++) { try { $h = Invoke-RestMethod http://127.0.0.1:5093/api/health; break } catch { Start-Sleep -Milliseconds 100 } }
Check 'the program runs without the app' ($h.version -eq $Version)
$d = Invoke-RestMethod http://127.0.0.1:5093/api/docs -Method Post -ContentType application/json -Body '{"title":"Made","format":"md","content":"About [[Welcome]]."}'
Check 'an agent can write' (Test-Path "$me\quartzite-store\made.md")
Invoke-Expression (Get-Content -Raw "$PSScriptRoot\..\install.ps1")
Check 'it updates while it runs' (-not $p.HasExited -and (Test-Path "$app\version.txt"))
$p.Kill(); $p.WaitForExit()

Add-Content "$me\from\$zip" 'x'
$why = try { Invoke-Expression (Get-Content -Raw "$PSScriptRoot\..\install.ps1"); 'installed' } catch { "$_" }
Check 'a damaged download is refused' ($why -match 'checksum')
Check 'and the old one still works' ((& "$app\bin\quartzite.exe" -version) -like 'quartzite*')
