# TOPCRAFT - copia tu configuración de video, sonido y shaders al pack, para que les llegue a todos.
# Uso (en E:\TOPCRAFT\repo):
#   .\copiar-config.ps1              copia la config de tu instancia al repo y actualiza packwiz
#   .\copiar-config.ps1 -SoloMarcar  solo vuelve a marcar los archivos como "preservar" (lo llama publicar-mod.ps1)
# Los archivos marcados se copian a cada jugador SOLO la primera vez: si después cambia algo
# (volumen, teclas, brillo), no se le pisa en cada actualización.
param([switch]$SoloMarcar)
$ErrorActionPreference = 'Stop'
$repo = $PSScriptRoot
$inst = Join-Path $env:APPDATA '.minecraft\modpacks\topcraft-deadlock'

# Archivos de configuración del cliente que se llevan al pack (si existen en tu instancia)
$archivos = @(
  'options.txt',                       # video, sonido, teclas, idioma, FOV, brillo
  'config\embeddium-options.json',     # opciones de video de Embeddium
  'config\oculus.properties',          # shader elegido y si arranca prendido
  'config\xaero\minimap.txt',          # minimapa (si lo configuraste)
  'config\xaerominimap.txt'
)

if (-not $SoloMarcar) {
  if (-not (Test-Path $inst)) { Write-Host "No encontré la instancia en $inst" -ForegroundColor Red; exit 1 }
  foreach ($a in $archivos) {
    $src = Join-Path $inst $a
    if (Test-Path $src) {
      $dst = Join-Path $repo $a
      New-Item -ItemType Directory -Force -Path (Split-Path $dst) | Out-Null
      Copy-Item $src $dst -Force
      Write-Host "Copiado $a" -ForegroundColor Green
    }
  }
  # Ajustes de cada shader (el .txt que Oculus guarda al lado del zip)
  Get-ChildItem (Join-Path $inst 'shaderpacks\*.txt') -ErrorAction SilentlyContinue | ForEach-Object {
    New-Item -ItemType Directory -Force -Path (Join-Path $repo 'shaderpacks') | Out-Null
    Copy-Item $_.FullName (Join-Path $repo ('shaderpacks\' + $_.Name)) -Force
    Write-Host ('Copiado shaderpacks\' + $_.Name) -ForegroundColor Green
  }
  # Quitar de options.txt lo que es personal de tu PC
  $opt = Join-Path $repo 'options.txt'
  if (Test-Path $opt) {
    (Get-Content $opt) | Where-Object { $_ -notmatch '^(lastServer|fullscreenResolution|overrideWidth|overrideHeight|joinedFirstServer|onboardAccessibility):' } |
      Set-Content $opt -Encoding UTF8
  }
  Push-Location $repo; & .\packwiz.exe refresh; Pop-Location
}

# Marcar como "preserve" en index.toml todo lo que sea configuración del jugador
$idx = Join-Path $repo 'index.toml'
$txt = [IO.File]::ReadAllText($idx) -replace "`r`n", "`n"
$bloques = $txt -split "\[\[files\]\]"
$cambios = 0
for ($i = 1; $i -lt $bloques.Count; $i++) {
  $b = $bloques[$i]
  if ($b -match 'file = "([^"]+)"') {
    $f = $Matches[1]
    $esConfig = ($f -eq 'options.txt') -or ($f -eq 'config/embeddium-options.json') -or ($f -eq 'config/oculus.properties') -or
                ($f -like 'config/xaero*') -or ($f -like 'shaderpacks/*.txt')
    if ($esConfig -and $b -notmatch 'preserve = true') {
      $bloques[$i] = $b.TrimEnd("`n") + "`npreserve = true`n`n"
      $cambios++
    }
  }
}
if ($cambios -gt 0) {
  $nuevo = ($bloques -join "[[files]]").TrimEnd("`n") + "`n"
  [IO.File]::WriteAllText($idx, $nuevo, (New-Object Text.UTF8Encoding $false))
  # pack.toml guarda la huella de index.toml: hay que actualizarla
  $hash = (Get-FileHash $idx -Algorithm SHA256).Hash.ToLower()
  $pack = Join-Path $repo 'pack.toml'
  $p = [IO.File]::ReadAllText($pack) -replace 'hash = "[0-9a-f]{64}"', ('hash = "' + $hash + '"')
  [IO.File]::WriteAllText($pack, $p, (New-Object Text.UTF8Encoding $false))
  Write-Host "Marcados $cambios archivos para no pisar la config de cada jugador." -ForegroundColor Green
}
if (-not $SoloMarcar) { Write-Host 'Listo. Ahora commit + push en GitHub Desktop.' -ForegroundColor Green }
