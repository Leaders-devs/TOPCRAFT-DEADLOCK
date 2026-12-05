# TopCraft - Deadlock Edition: arma el pack con packwiz (Forge 1.20.1)
# Uso: clic derecho > Ejecutar con PowerShell (desde E:\TOPCRAFT\pack)
$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot

if (-not (Test-Path ".\packwiz.exe")) {
  Write-Host "Falta packwiz.exe en esta carpeta. Bajalo de GitHub Actions (ver instrucciones de Claude)." -ForegroundColor Red
  Read-Host "Enter para cerrar"; exit 1
}

if (-not (Test-Path ".\pack.toml")) {
  .\packwiz.exe init --name "TopCraft - Deadlock Edition" --author "Los Tops" --version 0.1.0 --mc-version 1.20.1 --modloader forge --forge-latest -r
}

$mods = @(
  # Optimizacion
  "embeddium","oculus","ferrite-core","modernfix","entityculling","canary","spark","chunky",
  # Aventura y jefes
  "when-dungeons-arise","yungs-better-dungeons","yungs-better-strongholds","yungs-better-mineshafts",
  "yungs-better-nether-fortresses","mowzies-mobs","bosses-of-mass-destruction-forge","alexs-mobs",
  # Combate y utilidad
  "simply-swords","curios","jei","jade","xaeros-minimap","xaeros-world-map","simple-voice-chat",
  # NPCs y skins
  "easy-npc","offlineskins"
)

$fallidos = @()
foreach ($m in $mods) {
  Write-Host "`n== $m ==" -ForegroundColor Cyan
  .\packwiz.exe modrinth add $m -y
  if ($LASTEXITCODE -ne 0) { $fallidos += $m }
}

.\packwiz.exe refresh
Write-Host "`nListo." -ForegroundColor Green
if ($fallidos.Count -gt 0) {
  Write-Host "No se pudieron agregar (pasale esta lista a Claude):" -ForegroundColor Yellow
  $fallidos | ForEach-Object { Write-Host " - $_" }
  $fallidos | Out-File fallidos.txt
}
Read-Host "Enter para cerrar"
