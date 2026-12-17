param(
    [Parameter(Position = 0)]
    [string]$Query
)

if (-not $PSBoundParameters.ContainsKey("Query")) {
    $Query = $env:AYANDICT_QUERY
}

if ([string]::IsNullOrWhiteSpace($Query)) {
    [Console]::Error.WriteLine("Usage: scan-query.bat <query>")
    exit 1
}

. (Join-Path $PSScriptRoot "send-scanpopup.ps1")
Send-AyanDictScanPopup -Query $Query
