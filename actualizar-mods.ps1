# TOPCRAFT - saca y agrega los mods de la lista "Mods por añadir" (correr en E:\TOPCRAFT\repo)
$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot
if (-not (Test-Path ".\packwiz.exe")) { Write-Host "Falta packwiz.exe en esta carpeta" -ForegroundColor Red; Read-Host; exit 1 }

# Se van: Easy NPC (tenemos NPCs propios) y Warp Book (tenemos el Libro de Viaje)
$sacar = @("easy-npc", "easy-npc-core", "easy-npc-config-ui", "warp-book")

# Entran (todos de Modrinth; las dependencias se agregan solas)
$agregar = @(
  "endrem",                  # End Remastered: ojos especiales para abrir el End
  "end-remastered-promax",   # los ojos como accesorios de Curios
  "alexs-caves",             # 6 biomas de cuevas (usa Citadel)
  "blood-magic",             # magia de sangre
  "cognition",               # obelisco para guardar experiencia
  "ad-astra"                 # espacio liviano (si no lo quieren, borren esta línea)
)

foreach ($m in $sacar) {
  if (Test-Path ".\mods\$m.pw.toml") { Write-Host "Sacando $m" -ForegroundColor Yellow; .\packwiz.exe remove $m }
}
$fallidos = @()
foreach ($m in $agregar) {
  Write-Host "`n== $m ==" -ForegroundColor Cyan
  .\packwiz.exe modrinth add $m -y
  if ($LASTEXITCODE -ne 0) { $fallidos += $m }
}
.\packwiz.exe refresh
if ($fallidos.Count -gt 0) {
  Write-Host "`nNo se pudieron agregar (pasale la lista a Claude):" -ForegroundColor Yellow
  $fallidos | ForEach-Object { Write-Host " - $_" }
  $fallidos | Out-File fallidos-mods.txt
} else { Write-Host "`nListo: mods actualizados." -ForegroundColor Green }
Read-Host "Enter para cerrar"
