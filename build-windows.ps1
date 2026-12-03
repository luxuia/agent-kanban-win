# Build the Windows port of Agent Kanban.
# Go 1.27.3+ must be on PATH. A portable Go under ../tools/go/bin is used
# automatically when present.
$ErrorActionPreference = 'Stop'

$portableGo = Join-Path (Split-Path $PSScriptRoot -Parent) 'tools\go\bin'
if (Test-Path $portableGo) { $env:PATH = "$portableGo;$env:PATH" }

$env:GOPROXY = 'https://goproxy.cn,direct'
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'

Set-Location $PSScriptRoot

Write-Host '== go version =='
go version

Write-Host '== gofmt check =='
$gofmt = gofmt -l .
if ($gofmt) { Write-Host "unformatted: $gofmt"; gofmt -w . }

Write-Host '== go build =='
$out = Join-Path $PSScriptRoot 'agent-kanban.exe'
go build -o $out .
if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

Get-Item $out | Select-Object FullName, Length
