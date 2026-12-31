# Installs the latest Quartzite on Windows. Run it again to update.
#
#   irm https://github.com/bachittle/quartzite/releases/latest/download/install.ps1 | iex
#
# It downloads one zip, checks it against the release's checksums, and puts it in
# %LOCALAPPDATA%\Programs\Quartzite, with icons on the desktop and in the Start
# menu. It needs no administrator and never touches your documents.
#
#   $env:QUARTZITE_VERSION = 'v0.1.0'   installs that release instead of the latest

# Everything is in a block, so a download cut off halfway runs nothing.
& {
  $ErrorActionPreference = 'Stop'; $ProgressPreference = 'SilentlyContinue'
  if (-not [Environment]::Is64BitOperatingSystem) { throw 'Quartzite needs a 64-bit Windows.' }
  [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
  $to = "$env:LOCALAPPDATA\Programs\Quartzite"
  if (Test-Path "$to\other.json") { throw "$to holds a Quartzite that was set up for another computer, so nothing was changed." }

  $releases = 'https://github.com/bachittle/quartzite/releases'
  $from = if ($env:QUARTZITE_FROM) { $env:QUARTZITE_FROM } elseif ($env:QUARTZITE_VERSION) { "$releases/download/$env:QUARTZITE_VERSION" } else { "$releases/latest/download" } # the first is for scripts/test-windows.ps1
  $file = 'quartzite_windows_amd64.zip'
  $tmp = Join-Path ([IO.Path]::GetTempPath()) "quartzite-$([guid]::NewGuid())"
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    Write-Host "Downloading $file"
    foreach ($f in $file, 'checksums.txt') { if (Test-Path $from) { Copy-Item "$from\$f" $tmp } else { Invoke-WebRequest -UseBasicParsing "$from/$f" -OutFile "$tmp\$f" } }
    $want = Get-Content "$tmp\checksums.txt" | ForEach-Object { $h, $n = $_ -split '\s+\*?', 2; if ($n -eq $file) { $h } }
    if (-not $want -or (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash -ne $want) { throw 'The download does not match its checksum, so nothing was installed.' }
    Expand-Archive "$tmp\$file" "$tmp\new"

    # A file in use cannot be replaced on Windows, but it can be renamed. An app
    # that is open then offers a restart; it looks at version.txt, so that goes last.
    New-Item -ItemType Directory -Force "$to\bin" | Out-Null
    Get-ChildItem $to -Recurse -Filter *.old | Remove-Item -Force -ErrorAction SilentlyContinue
    foreach ($f in Get-ChildItem "$tmp\new" -Recurse -File | Sort-Object { $_.Name -eq 'version.txt' }) {
      $t = Join-Path $to $f.FullName.Substring("$tmp\new\".Length)
      if (Test-Path $t) { Move-Item -Force $t "$t.$(Get-Random).old" }
      Copy-Item $f.FullName $t
    }
    Get-ChildItem $to -Recurse -Filter *.old | Remove-Item -Force -ErrorAction SilentlyContinue
  } finally { Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue }

  $shell = New-Object -ComObject WScript.Shell
  foreach ($folder in 'Desktop', 'Programs') {
    $l = $shell.CreateShortcut("$([Environment]::GetFolderPath($folder))\Quartzite.lnk")
    $l.TargetPath = "$to\Quartzite.exe"; $l.WorkingDirectory = $to; $l.Save()
  }
  $path = [Environment]::GetEnvironmentVariable('Path', 'User')
  if (($path -split ';') -notcontains "$to\bin") { [Environment]::SetEnvironmentVariable('Path', "$path;$to\bin".TrimStart(';'), 'User') }

  Write-Host "Installed $(& "$to\bin\quartzite.exe" -version)"
  Write-Host 'Open Quartzite from the Start menu or the desktop.'
}
