# Helper for mvnw.cmd: ensures the pinned Maven distribution is present and prints its home.
$ErrorActionPreference = 'Stop'
$props = @{}
Get-Content (Join-Path $PSScriptRoot 'maven-wrapper.properties') |
  Where-Object { $_ -match '^[^#].*=' } |
  ForEach-Object { $k, $v = $_ -split '=', 2; $props[$k.Trim()] = $v.Trim() }
$url  = $props['distributionUrl']
$sha  = $props['distributionSha512Sum']
$name = [IO.Path]::GetFileName($url) -replace '-bin\.zip$', ''
$userHome = if ($env:MAVEN_USER_HOME) { $env:MAVEN_USER_HOME } else { Join-Path $HOME '.m2' }
$distRoot = Join-Path $userHome "wrapper\dists\$name"
$mvnHome  = Join-Path $distRoot $name
if (-not (Test-Path (Join-Path $mvnHome 'bin\mvn.cmd'))) {
  New-Item -ItemType Directory -Force $distRoot | Out-Null
  $tmp = Join-Path $distRoot "$name.zip.part"
  [Console]::Error.WriteLine("mvnw: downloading $url")
  [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
  Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $tmp
  if ($sha) {
    $actual = (Get-FileHash -Algorithm SHA512 $tmp).Hash.ToLower()
    if ($actual -ne $sha.ToLower()) { Remove-Item $tmp; throw "mvnw: SHA-512 mismatch for $url" }
  }
  Expand-Archive -Force -Path $tmp -DestinationPath $distRoot
  Remove-Item $tmp
}
Write-Output $mvnHome
