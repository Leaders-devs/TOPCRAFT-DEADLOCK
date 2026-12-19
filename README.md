# TOPCRAFT — Deadlock Edition

Modpack y mod propio del server de Minecraft anual de **los Tops** (Ingeniería en Computación, FACET · UNT).
Forge **1.20.1** (47.4.29) · Hardcore con vidas · Abre el **domingo 20/12/2026 a las 12:00**.

- Página, instalador y manual: https://leaders-devs.github.io/TOPCRAFT-DEADLOCK/
- Server: `35.215.201.126`
- Discord: https://discord.gg/BCjDX7sMS

Hecho por **CartoneroFacha** y **Ulises_SB**.

---

## Cómo instalarlo (jugadores)

1. Bajar `Instalar-TopCraft.exe` desde la página o desde *Releases*.
2. Abrirlo, elegir la memoria (ya viene la recomendada para tu PC) e instalar.
3. Abrir el launcher y jugar con el perfil **TOPCRAFT**.

Cada vez que abrís el juego, el actualizador baja solo los mods nuevos o cambiados. No hay que reinstalar nada.

---

## Qué trae el pack

**Mundo y exploración**
Terralith · YUNG's (mazmorras, fortalezas, minas, templos, monumentos, puentes y más) · When Dungeons Arise (+ Seven Seas) · Dungeons Enhanced · Repurposed Structures · Towns and Towers · Explorify · Structory · End Remastered.

**Mobs y jefes**
Alex's Mobs · Alex's Caves · L_Ender's Cataclysm · Mowzie's Mobs · Bosses of Mass Destruction · Aquamirae.

**Magia, armas y equipo**
Iron's Spells 'n Spellbooks · Botania · Blood Magic · EvilCraft · Artifacts · Relics · Simply Swords · Cognition.

**Comodidades**
Diorama (minimapa y mapa del mundo) · Zume (zoom) · JEI · Jade · Simply Tooltips · Sophisticated Backpacks · Iron Chests · Ender Storage · Supplementaries · Rechiseled · Simple Voice Chat · What Are They Up To · WaterFrames · Skin Restorer.

**Rendimiento**
Embeddium · Oculus (con Complementary Reimagined, apagado por defecto) · ModernFix · FerriteCore · Entity Culling · ImmediatelyFast · Dynamic FPS · BadOptimizations · Memory Leak Fix · Canary · AI Improvements · Clumps · FastFurnace · FastWorkbench · Spark · Chunky.

Más las librerías que necesitan (están todas en `mods/`).

---

## El mod TopCraft

Es nuestro (`mods/topcraft.jar`) y arma las reglas del server.

**Vidas y muerte**
- Cada jugador tiene **3 vidas**. Al perder una, hay una cinemática corta y reaparece viendo en blanco y negro hasta que vuelve el color.
- Con la última muerte sale **DEADLOCK**: queda de espectador un rato y después el server lo saca.
- Un eliminado puede volver si los demás lo eligen en una **votación de resurrección**.

**Días y dificultad**
- El día del server avanza solo una vez por día real, a una hora configurable.
- Los admins arman un **calendario** de cambios de dificultad (leves y duros), día por día. Un día puede no tener cambios.
- Cada día nuevo muestra un **cartel** con lo que cambió. La tecla **H** muestra todos los cambios, los objetos y los crafteos.

**Eventos**
- Una **ruleta de eventos** se carga con el tiempo jugado y gira sola cuando se llena. Su barra se ve en la H.

**Equipos**
- Equipos con color, chat privado (`/topeq`) y nada de daño entre compañeros.
- El Tab, el chat y el nombre sobre la cabeza muestran el equipo y las vidas de cada uno.

**NPCs**
- Profesores y personajes con diálogos, misiones y tiendas.
- Se puede **charlar libremente** con ellos: responde una IA en personaje, con un límite diario que no se muestra.
- Los jugadores pueden comprar un **puesto de tienda** propio.

**Contenido nuevo**
- Estructuras propias: Bastión del Ocaso, Ingenio Abandonado, Lab de Redes, Lab de Micro y Subestación.
- Jefes propios, ítems (tótems, manzanas, la espada IEEE, el rifle TrueRMS, mate, empanadas…) y el **Libro de Viaje** para teletransportarse.
- El Altar de Compilación.
- Algunos objetos se **desbloquean** a partir de cierto día.

**HUD (tecla F8)**
- Día y FPS, tu equipo y vidas, y una flecha con la distancia a cada compañero conectado.

**Seguridad**
- **PIN de 4 números** al entrar (el server no es premium), para que nadie use tu nombre.
- Zonas protegidas en el spawn.

**Panel de admin** (`/topadmin`)
- Jugadores, calendario, reglas, objetos, eventos y opciones (PvP, Nether/End, duración de eventos, horario del cambio de día…).
- **Modo mantenimiento**: avisa 30 segundos y deja conectados solo a los admins.

`/tophelp` muestra todos los comandos en el juego.

---

## Cómo funciona por dentro

- **packwiz**: cada mod es un archivo `mods/*.pw.toml` con su link y su hash. `index.toml` es la lista que leen los clientes.
- **Actualizador** (`updater-src/`): se engancha al arrancar el juego y corre `packwiz-installer` contra este repo.
- **Instalador** (`installer-src/`): un `.exe` en Go que crea el perfil en el launcher, copia el actualizador y aplica la configuración inicial (`config/topcraft/defaults/`).
- **GitHub Actions** (`.github/workflows/instalador.yml`): compila el instalador y el actualizador, y los publica en *Releases*.
- **Página** (`docs/`): GitHub Pages. Las descargas se habilitan solas el día de apertura.
- El código fuente del mod TopCraft no está en este repo: acá solo va el `.jar` compilado.

---

## Para los admins

| Quiero… | Hago… |
|---|---|
| Publicar una versión nueva del mod | `.\publicar-mod.ps1` → commit + push → copiar `mods\topcraft.jar` al server |
| Agregar un mod | `.\packwiz.exe modrinth add <nombre> -y` → `.\packwiz.exe refresh` → commit + push |
| Sacar un mod | borrar su `.pw.toml` → `.\packwiz.exe refresh` → commit + push (si iba en el server, sacarlo también de ahí) |
| Cambiar la configuración inicial de todos | `.\copiar-config.ps1` (con `-Forzar` también pisa la de los que ya jugaron) |
| Saber qué se cambia sin compilar ni sacar instalador | leer `GUIA-ARCHIVOS.md` |

**Nunca subir** `config/topcraft/ia.json`: tiene las claves de la IA y va solo en la carpeta del server (ya está en el `.gitignore`).
