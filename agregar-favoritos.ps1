# TOPCRAFT - agrega los mods favoritos de los Tops al pack (correr en E:\TOPCRAFT\repo)
$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot
if (-not (Test-Path ".\packwiz.exe")) { Write-Host "Falta packwiz.exe en esta carpeta" -ForegroundColor Red; Read-Host; exit 1 }

$mods = @(
  "botania",                    # magia natural (trae Patchouli)
  "evilcraft",                  # magia oscura (trae Cyclops Core)
  "relics-mod",                 # reliquias con habilidades (trae Octo Lib)
  "iron-chests",                # cofres de hierro, oro, diamante...
  "rechiseled",                 # cincel moderno (reemplazo de Chisel)
  "warp-book",                  # libro de teletransporte
  "irons-spells-n-spellbooks"   # magia y hechizos (reemplazo de Wizardry)
)

$fallidos = @()
foreach ($m in $mods) {
  Write-Host "`n== $m ==" -ForegroundColor Cyan
  .\packwiz.exe modrinth add $m -y
  if ($LASTEXITCODE -ne 0) { $fallidos += $m }
}
.\packwiz.exe refresh
if ($fallidos.Count -gt 0) {
  Write-Host "`nNo se pudieron agregar (pasale la lista a Claude):" -ForegroundColor Yellow
  $fallidos | ForEach-Object { Write-Host " - $_" }
  $fallidos | Out-File fallidos-favoritos.txt
} else { Write-Host "`nTodos agregados." -ForegroundColor Green }
Read-Host "Enter para cerrar"
