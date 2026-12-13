# TOPCRAFT - copia tu configuración de video, sonido y shaders al pack, para que les llegue a todos.
# Uso (en E:\TOPCRAFT\repo):   .\copiar-config.ps1
#
# Copia tu config a config\topcraft\defaults\ (dentro del pack). El actualizador la pone en su lugar
# SOLO la primera vez que cada jugador abre el juego; después cada uno cambia lo que quiera.
# Si querés volver a mandarla a TODOS (pisando lo que tengan), usá:  .\copiar-config.ps1 -Forzar
param([switch]$Forzar, [switch]$SoloMarcar)
$ErrorActionPreference = 'Stop'
if ($SoloMarcar) { exit 0 }   # compatibilidad con publicar-mod.ps1 viejo: ya no hace falta marcar nada
$repo = $PSScriptRoot
$inst = Join-Path $env:APPDATA '.minecraft\modpacks\topcraft-deadlock'
$def  = Join-Path $repo 'config\topcraft\defaults'

$archivos = @(
  'options.txt',                       # video, sonido, teclas, idioma, FOV, brillo
  'config\embeddium-options.json',     # opciones de video de Embeddium
  'config\oculus.properties',          # shader elegido y si arranca prendido
  'config\xaero\minimap.txt',          # minimapa (si lo configuraste)
  'config\xaerominimap.txt'
)

if (-not (Test-Path $inst)) { Write-Host "No encontré la instancia en $inst" -ForegroundColor Red; exit 1 }
foreach ($a in $archivos) {
  $src = Join-Path $inst $a
  if (Test-Path $src) {
    $dst = Join-Path $def $a
    New-Item -ItemType Directory -Force -Path (Split-Path $dst) | Out-Null
    Copy-Item $src $dst -Force
    Write-Host "Copiado $a" -ForegroundColor Green
  }
}
# Ajustes de cada shader (el .txt que Oculus guarda al lado del zip)
Get-ChildItem (Join-Path $inst 'shaderpacks\*.txt') -ErrorAction SilentlyContinue | ForEach-Object {
  New-Item -ItemType Directory -Force -Path (Join-Path $def 'shaderpacks') | Out-Null
  Copy-Item $_.FullName (Join-Path $def ('shaderpacks\' + $_.Name)) -Force
  Write-Host ('Copiado shaderpacks\' + $_.Name) -ForegroundColor Green
}
# Quitar de options.txt lo que es personal de tu PC
$opt = Join-Path $def 'options.txt'
if (Test-Path $opt) {
  (Get-Content $opt) | Where-Object { $_ -notmatch '^(lastServer|fullscreenResolution|overrideWidth|overrideHeight|joinedFirstServer|onboardAccessibility|resourcePacks|incompatibleResourcePacks):' } |
    Set-Content $opt -Encoding UTF8
}
$ver = Join-Path $def 'version.txt'
if (-not (Test-Path $ver)) { Set-Content $ver '1' }
if ($Forzar) {
  $n = [int](Get-Content $ver | Select-Object -First 1) + 1
  Set-Content $ver "$n"
  Write-Host "Versión de la config: $n (se les vuelve a aplicar a todos la próxima vez que abran el juego)." -ForegroundColor Yellow
}
Push-Location $repo; & .\packwiz.exe refresh; Pop-Location
Write-Host 'Listo. Ahora commit + push en GitHub Desktop.' -ForegroundColor Green
