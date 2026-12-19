# TOPCRAFT · Qué puedo tocar y qué hay que rehacer

Hay 3 niveles. Cuanto más arriba, más fácil:

| Nivel | Qué hacés | Llega a los jugadores |
|---|---|---|
| **A. En el juego** (panel `/topadmin`, comandos, archivos del server) | Nada más | Al instante |
| **B. Pack** (archivos del repo) | `commit + push` en GitHub Desktop | La próxima vez que abran el juego |
| **C. Mod** (código en `E:\TOPCRAFT\mod`) | `.\publicar-mod.ps1` y después `commit + push` | La próxima vez que abran el juego (todos tienen que tener la misma versión que el server) |
| **D. Instalador** (`installer-src`, `updater-src`) | `commit + push` y correr **Actions > Publicar instalador** con versión nueva | Solo quien lo baja y reinstala |

---

## A. Sin actualizar nada (en el juego o en la carpeta del server)

**Panel `/topadmin`** (se guarda en el mundo):
- **Jugadores**: vidas, revivir, equipo, inventario, tp.
- **Calendario**: el orden de los cambios (playlist). Cada día salen los 2 leves y el duro que estén más arriba. Lo que ya salió no se mueve.
- **Reglas**: prender/apagar una regla aunque ya haya salido.
- **Objetos**: desde qué día se puede usar cada ítem o aparece cada mob.
- **Día y eventos**: cambiar el día, girar la ruleta, forzar un evento, ver la energía de caos.
- **Opciones**: PvP, castigo, Nether/End, costos, PIN, echar eliminados, **hora del cambio de día** (hora de Argentina), ruleta automática y su ritmo, duración de eventos. También con `/topopciones <clave> <valor>`.

**Archivos del server** (en la carpeta del server del host, no en el repo):
- `config/topcraft/dias.json` → texto, parámetros y orden inicial de los cambios. Después de editarlo: `/topdia recargar` o el botón "Recargar dias.json". Se puede apagar uno con `"activa": false` y darle duración con `"duracion": N` (días).
- `config/topcraft/npcs/*.json` → perfiles de NPC (los arma el Editor de NPCs). `/topnpc recargar`.
- `config/topcraft/npcs/skins/*.png` → skins de NPC (64x64). Se eligen en el editor con "Skin: Del server"; no hace falta mandarlas a los jugadores.
- `world/serverconfig/topcraft-server.toml` → cofre de muerte y fuego amigo. Reiniciar el server.
- `server.properties` → `pvp=true` (si no, nadie se pega aunque el panel diga PvP SÍ), `online-mode=false` y `spawn-protection=0` (si no, los que no son op no pueden abrir cofres ni puertas cerca del spawn; para eso están las zonas de `/topzona`).
- `config/topcraft/ia.json` → IA de los NPC: claves y servicios (Groq, OpenRouter, Gemini, DeepSeek). Se crea solo la primera vez que arranca el server. Va SOLO en el server, nunca en el repo. Después de editarlo: `/topia recargar`; `/topia` muestra el estado.

## B. Pack (repo, sin tocar el mod)

| Archivo / carpeta | Qué cambia |
|---|---|
| `mods/*.pw.toml` | Agregar o sacar mods (`.\packwiz.exe modrinth add <nombre> -y` y después `.\packwiz.exe refresh`). Si es un mod que también va en el server, el host lo tiene que poner igual. |
| `config/topcraft/defaults/` | Configuración inicial de video, sonido, teclas y shader. Se copia **solo la primera vez**. Se arma con `.\copiar-config.ps1`; con `-Forzar` se vuelve a aplicar a todos. |
| `config/topcraft/menu/fondo.gif` (o .png) | Fondo del menú principal. |
| `config/topcraft/sonidos/*.ogg` | Sonidos propios (`death.ogg`, `life_lost.ogg`, etc.). `sonidos/minecraft/...` reemplaza sonidos de Minecraft. |
| `shaderpacks/*.pw.toml` | Shaders que se bajan. |
| `novedades.txt` | Las novedades de la terminal del menú (las lee de GitHub, no hace falta ni que actualicen). |
| `docs/` | La página (GitHub Pages). No llega al juego. |

Después de tocar algo del pack: `.\packwiz.exe refresh` (lo hace solo `publicar-mod.ps1` y `copiar-config.ps1`) y `commit + push`.

## C. Mod (hay que recompilar con `publicar-mod.ps1`)

Todo lo que está en `E:\TOPCRAFT\mod\src`:
- Código Java (comportamiento de ítems, jefes, eventos, NPCs, tiendas, pantallas, la guía de la H).
- `src/main/resources/assets/topcraft/` → texturas, modelos, idiomas (nombres de ítems), sonidos por defecto.
- `src/main/resources/data/topcraft/recipes/` → recetas de mesa.
- La lista de eventos de la ruleta, los días por defecto de los objetos, el texto por defecto de `dias.json` (solo se usa si el server todavía no tiene el archivo).

El server y todos los jugadores tienen que tener el mismo `topcraft.jar`: después de publicar, el host tiene que copiar el jar nuevo a la carpeta `mods` del server.

## D. Instalador (`.exe`, hay que publicar versión nueva)

- `installer-src/` → pantallas del instalador, RAM recomendada, versión de Forge, perfil del launcher.
- `updater-src/topcraft/UpdaterAgent.java` → el actualizador que corre antes del juego (va metido dentro del .exe).
- Cambiar la versión de Forge o de Minecraft.

Si solo cambiás A, B o C, **no** hace falta un instalador nuevo.
