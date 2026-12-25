# Send one Scaffold workout operation via curl.exe without automatic retries.
[CmdletBinding(DefaultParameterSetName = 'Inline')]
param(
    [Parameter(Position = 0)] [string]$Tool = 'help',
    [Parameter(ParameterSetName = 'Inline')] $Body = @{},
    [Parameter(ParameterSetName = 'File', Mandatory = $true)] [string]$File
)
$ErrorActionPreference = 'Stop'
$reads = 'list_workout_categories', 'list_workouts', 'get_workout', 'list_exercises', 'get_exercise_history'
$writes = 'create_workout', 'append_exercise', 'append_sets', 'update_workout', 'update_exercise'
if ($Tool -eq 'help') {
    Write-Output 'workout.ps1 <tool> [-Body <hashtable or JSON> | -File <UTF-8 JSON file>]'
    Write-Output 'doctor checks connectivity with list_workout_categories'
    Write-Output ($reads + $writes -join ', ')
    return
}
if ($Tool -eq 'doctor') { $Tool = 'list_workout_categories' }
if ($Tool -cnotin ($reads + $writes)) { throw 'Unknown workout tool' }

$url = $env:SCAFFOLD_URL
if (!$url) {
    $config = Join-Path $HOME '.scaffold/url'
    if (!(Test-Path -LiteralPath $config)) { throw 'Set SCAFFOLD_URL or create ~/.scaffold/url' }
    $url = Get-Content -LiteralPath $config -Raw -Encoding UTF8
}
$url = $url.Trim().TrimEnd('/')
if ($url -cnotmatch '^https?://([a-zA-Z0-9._-]+|\[[0-9a-fA-F:]+\])(:[0-9]{1,5})?$') {
    throw 'Expected a base URL like http://host:8080 without a path'
}
if ($File) {
    $Body = Get-Content -LiteralPath $File -Raw -Encoding UTF8
}
$json = if ($Body -is [string]) { $Body } else { ConvertTo-Json -InputObject $Body -Depth 24 -Compress }
if (!$json.TrimStart().StartsWith('{')) { throw 'Expected a JSON object' }
$params = ConvertFrom-Json -InputObject $json
if ($Tool -in $writes -and ($params.request_id -isnot [string] -or !$params.request_id.Trim())) {
    throw 'Provide a unique request_id and keep it for retries'
}

# PowerShell 5.1 uses ASCII for pipelines to native commands by default.
$previous = [Console]::OutputEncoding
try {
    $OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
    $argsCurl = @('-q', '-sS', '--noproxy', '*', '--connect-timeout', '5', '--max-time', '30',
        '-H', 'Content-Type: application/json', '--data-binary', '@-', '-w', '\n%{http_code}',
        "$url/api/agent/$Tool")
    $lines = @($json | curl.exe @argsCurl)
    if ($LASTEXITCODE) {
        throw "curl failed ($LASTEXITCODE). For writes retry only with identical parameters and request_id"
    }
    $code = $lines[-1]
    $result = ($lines[0..($lines.Count - 2)] -join [Environment]::NewLine).Trim()
    if ($code -notmatch '^2\d\d$') { throw "HTTP $code $result" }
    if (!$result.StartsWith('{')) { throw 'Expected a JSON object from Scaffold' }
    $null = ConvertFrom-Json -InputObject $result
    Write-Output $result
} finally {
    [Console]::OutputEncoding = $previous
}
