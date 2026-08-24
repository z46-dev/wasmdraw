$ErrorActionPreference = "Stop"
$env:GOOS = "js"
$env:GOARCH = "wasm"
$repositoryRoot = Split-Path -Parent $PSScriptRoot

Push-Location $repositoryRoot
try {
    $targets = @(
        @{ Source = "./ctx2d/example/src"; Output = "./ctx2d/example/public/main.wasm" },
        @{ Source = "./webgl/example/src"; Output = "./webgl/example/public/main.wasm" },
        @{ Source = "./webgl2/example/src"; Output = "./webgl2/example/public/main.wasm" }
    )

	foreach ($target in $targets) {
		go build -o $target.Output $target.Source
		if ($LASTEXITCODE -ne 0) {
			exit $LASTEXITCODE
		}
    }
} finally {
    Pop-Location
}
