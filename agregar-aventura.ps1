# TOPCRAFT - agrega la tanda de mods de aventura al pack (correr en E:\TOPCRAFT\repo)
$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot
if (-not (Test-Path ".\packwiz.exe")) { Write-Host "Falta packwiz.exe en esta carpeta" -ForegroundColor Red; Read-Host; exit 1 }

$mods = @(
  # Mundo: terreno y biomas
  "terralith",  # tectonic se sacó del pack (dic 2026)
  # Estructuras y pueblos
  "towns-and-towers","repurposed-structures-forge","idas","structory","explorify",
  "dungeons-enhanced","when-dungeons-arise-seven-seas",
  "yungs-better-desert-temples","yungs-better-jungle-temples","yungs-better-ocean-monuments",
  "yungs-better-witch-huts","yungs-bridges","yungs-extras",
  # Jefes y mobs
  "l_enders-cataclysm","aquamirae","friends-and-foes","the-graveyard",
  # Botín y utilidad
  "artifacts","sophisticated-backpacks","supplementaries"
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
  $fallidos | Out-File fallidos-aventura.txt
} else { Write-Host "`nTodos agregados." -ForegroundColor Green }
Read-Host "Enter para cerrar"
