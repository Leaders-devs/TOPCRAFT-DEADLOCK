# Publica el mod TOPCRAFT en el pack: compila, copia el jar a mods/ y actualiza el indice de packwiz.
# Uso:   .\publicar-mod.ps1                      (compila y publica)
#        .\publicar-mod.ps1 -Nota "Texto nuevo"  (ademas agrega una linea a novedades.txt)
#        .\publicar-mod.ps1 -SinCompilar         (usa el jar que ya esta en build\libs)
# Despues: commit + push en GitHub Desktop. A los ~5 min los jugadores lo reciben al abrir el juego.
param([string]$Nota = "", [switch]$SinCompilar)
$ErrorActionPreference = 'Stop'
$repo = $PSScriptRoot
$mod  = Join-Path (Split-Path $repo -Parent) 'mod'

if (-not $SinCompilar) {
    Write-Host 'Compilando el mod...' -ForegroundColor Cyan
    Push-Location $mod
    & .\gradlew.bat build --stacktrace *> build-log.txt
    $ok = $LASTEXITCODE -eq 0
    Pop-Location
    if (-not $ok) { Write-Host 'Fallo la compilacion. Mira mod\build-log.txt' -ForegroundColor Red; exit 1 }
}

$jar = Get-ChildItem (Join-Path $mod 'build\libs\topcraft-*.jar') |
       Where-Object { $_.Name -notmatch 'unobfuscated|sources|slim|dev' } |
       Sort-Object LastWriteTime -Descending | Select-Object -First 1
if (-not $jar) { Write-Host 'No encontre el jar en mod\build\libs' -ForegroundColor Red; exit 1 }

Get-ChildItem (Join-Path $repo 'mods\topcraft*.jar') -ErrorAction SilentlyContinue | Remove-Item
Copy-Item $jar.FullName (Join-Path $repo 'mods\topcraft.jar')
Write-Host ('Copiado ' + $jar.Name + ' -> mods\topcraft.jar') -ForegroundColor Green

if ($Nota -ne "") {
    $nov = Join-Path $repo 'novedades.txt'
    $lines = Get-Content $nov
    $out = @($lines[0], $Nota) + $lines[1..($lines.Count - 1)]
    Set-Content -Path $nov -Value $out -Encoding UTF8
    Write-Host 'Novedad agregada.' -ForegroundColor Green
}

# Borra copias manuales viejas del mod en la instancia (si quedan, Forge crashea por mod duplicado)
$inst = Join-Path $env:APPDATA '.minecraft\modpacks\topcraft-deadlock\mods'
if (Test-Path $inst) {
    Get-ChildItem (Join-Path $inst 'topcraft-*.jar') -ErrorAction SilentlyContinue | ForEach-Object {
        Remove-Item $_.FullName; Write-Host ('Borrada copia manual: ' + $_.Name) -ForegroundColor Yellow
    }
}

Push-Location $repo
& .\packwiz.exe refresh
Pop-Location
# Vuelve a marcar la config de video/sonido como "preservar" (no pisa lo que cambie cada jugador)
if (Test-Path (Join-Path $repo 'copiar-config.ps1')) { & (Join-Path $repo 'copiar-config.ps1') -SoloMarcar }
Write-Host 'Listo. Ahora hace commit + push en GitHub Desktop.' -ForegroundColor Green
