$ErrorActionPreference = 'Stop'

$root = Resolve-Path (Join-Path $PSScriptRoot '..')
$files = git -C $root ls-files
$trackedText = foreach ($file in $files) {
    $path = Join-Path $root $file
    if (Test-Path -LiteralPath $path -PathType Leaf) {
        Get-Content -LiteralPath $path -Raw -ErrorAction SilentlyContinue
    }
}
$text = $trackedText -join "`n"

$emailMatches = [regex]::Matches($text, '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}') |
    ForEach-Object { $_.Value.ToLowerInvariant() } |
    Sort-Object -Unique
$allowedPublicEmails = @('hangjiang.guo0731@gmail.com')
$unexpectedEmails = $emailMatches | Where-Object {
    $_ -notin $allowedPublicEmails -and
    $_ -notmatch '@example\.(com|org|net|test|invalid)$' -and
    $_ -notmatch '@users\.noreply\.github\.com$' -and
    $_ -notmatch '@noreply\.github\.com$'
}
if ($unexpectedEmails) {
    throw "Unexpected email address in tracked files: $($unexpectedEmails -join ', ')"
}

$suspiciousAssignments = [regex]::Matches($text, '(?im)\b(password|token|secret|credential|private[_ -]?key)\s*[:=]\s*["''`]([^"''`\r\n]{8,})')
if ($suspiciousAssignments.Count -gt 0) {
    throw 'Tracked files contain a credential-like assignment. Replace it with a placeholder before publishing.'
}

$authors = git -C $root log --format='%ae' -n 20
$publicAuthorEmails = @('hangjiang.guo0731@gmail.com', 'opensource@example.org')
$unexpectedAuthors = $authors | Where-Object {
    $_ -and $_ -notin $publicAuthorEmails -and
    $_ -notmatch '@users\.noreply\.github\.com$' -and
    $_ -notmatch '@noreply\.github\.com$'
}
if ($unexpectedAuthors) {
    Write-Warning 'Recent commit authors include an address outside the public placeholder domains. Review the history before publishing.'
}

Write-Output 'Public-release checks passed.'

