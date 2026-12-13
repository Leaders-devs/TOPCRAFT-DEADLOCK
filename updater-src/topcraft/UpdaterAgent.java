package topcraft;

import java.io.File;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.lang.instrument.Instrumentation;
import java.nio.file.Paths;
import java.time.LocalDateTime;
import java.util.concurrent.TimeUnit;

/**
 * TopCraft Updater: agente Java que corre antes de que Forge cargue los mods.
 * 1. Ejecuta packwiz-installer-bootstrap para sincronizar la carpeta del juego con el repo.
 * 2. La primera vez, copia la configuración por defecto (config/topcraft/defaults/...) a su lugar:
 *    options.txt (video, sonido, teclas), config de Embeddium, shader, etc. Después no la vuelve a tocar,
 *    así cada jugador puede cambiar lo que quiera.
 * Si algo falla, el juego arranca igual con lo que ya tiene.
 */
public final class UpdaterAgent {
    static final String DEFAULT_PACK =
        "https://raw.githubusercontent.com/Leaders-devs/TOPCRAFT-DEADLOCK/main/pack.toml";

    /** Usa --gameDir de los argumentos de Minecraft; si no esta, la carpeta del jar. */
    static File findGameDir(File fallback) {
        String cmd = System.getProperty("sun.java.command", "");
        String[] parts = cmd.split(" ");
        for (int i = 0; i < parts.length - 1; i++) {
            if (parts[i].equals("--gameDir")) {
                StringBuilder sb = new StringBuilder(parts[i + 1]);
                for (int j = i + 2; j < parts.length && !parts[j].startsWith("--"); j++) sb.append(' ').append(parts[j]);
                File f = new File(sb.toString());
                if (f.isDirectory()) return f;
            }
        }
        return fallback;
    }

    /**
     * Copia config/topcraft/defaults/** a la carpeta del juego una sola vez (la primera vez que se juega,
     * o cuando el admin sube la "version" en config/topcraft/defaults/version.txt).
     * Esa primera vez pisa lo que haya, porque el launcher a veces crea un options.txt vacío antes.
     */
    static void applyDefaults(File gameDir, PrintWriter log) throws java.io.IOException {
        java.nio.file.Path root = gameDir.toPath();
        java.nio.file.Path src = root.resolve("config/topcraft/defaults");
        if (!java.nio.file.Files.isDirectory(src)) return;
        java.nio.file.Path verFile = src.resolve("version.txt");
        String version = java.nio.file.Files.isRegularFile(verFile) ? java.nio.file.Files.readString(verFile).trim() : "1";
        java.nio.file.Path flag = root.resolve("config/topcraft/.defaults-aplicados");
        if (java.nio.file.Files.isRegularFile(flag) && java.nio.file.Files.readString(flag).trim().equals(version)) return;
        int n = 0;
        try (java.util.stream.Stream<java.nio.file.Path> walk = java.nio.file.Files.walk(src)) {
            for (java.nio.file.Path f : (Iterable<java.nio.file.Path>) walk.filter(java.nio.file.Files::isRegularFile)::iterator) {
                java.nio.file.Path rel = src.relativize(f);
                if (rel.toString().equals("version.txt")) continue;
                java.nio.file.Path dst = root.resolve(rel.toString());
                java.nio.file.Files.createDirectories(dst.getParent());
                java.nio.file.Files.copy(f, dst, java.nio.file.StandardCopyOption.REPLACE_EXISTING);
                n++;
            }
        }
        java.nio.file.Files.writeString(flag, version);
        if (log != null) log.println("Configuración por defecto aplicada (" + n + " archivos, versión " + version + ").");
    }

    public static void premain(String args, Instrumentation inst) {
        File gameDir = null;
        PrintWriter log = null;
        try {
            File jar = Paths.get(UpdaterAgent.class.getProtectionDomain()
                    .getCodeSource().getLocation().toURI()).toFile();
            gameDir = findGameDir(jar.getParentFile());
            log = new PrintWriter(new FileWriter(new File(gameDir, "topcraft-updater.log"), false));
            log.println("[" + LocalDateTime.now() + "] TopCraft Updater");
            log.println("Carpeta del juego: " + gameDir);

            String packUrl = (args != null && !args.isBlank()) ? args.trim() : DEFAULT_PACK;
            File bootstrap = new File(gameDir, "packwiz-installer-bootstrap.jar");
            if (!bootstrap.isFile()) bootstrap = new File(jar.getParentFile(), "packwiz-installer-bootstrap.jar");
            if (!bootstrap.isFile()) {
                log.println("No se encontro " + bootstrap.getName() + ", se omite la actualizacion.");
                return;
            }
            String javaBin = Paths.get(System.getProperty("java.home"), "bin",
                    System.getProperty("os.name").toLowerCase().contains("win") ? "java.exe" : "java").toString();

            java.util.List<String> cmd = new java.util.ArrayList<>(java.util.List.of(
                    javaBin, "-jar", bootstrap.getAbsolutePath()));
            File installer = new File(bootstrap.getParentFile(), "packwiz-installer.jar");
            if (installer.isFile()) {
                // Usa la copia local y no consulta la API de GitHub (evita el error 403)
                cmd.addAll(java.util.List.of("--bootstrap-no-update", "--bootstrap-main-jar", installer.getAbsolutePath()));
            }
            cmd.addAll(java.util.List.of("-s", "client", "--pack-folder", gameDir.getAbsolutePath(), packUrl));
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.directory(gameDir);
            pb.environment().remove("JAVA_TOOL_OPTIONS");
            pb.redirectErrorStream(true);
            pb.redirectOutput(ProcessBuilder.Redirect.appendTo(new File(gameDir, "topcraft-updater-detalle.log")));
            log.println("Ejecutando: " + String.join(" ", pb.command()));
            log.flush();

            Process p = pb.start();
            if (!p.waitFor(5, TimeUnit.MINUTES)) {
                p.destroyForcibly();
                log.println("Tiempo agotado (5 min); el juego arranca sin actualizar.");
            } else {
                log.println("Termino con codigo " + p.exitValue());
                if (p.exitValue() == 0) {
                    // Guarda la version instalada para que el menu sepa si esta al dia
                    try {
                        java.net.http.HttpClient http = java.net.http.HttpClient.newHttpClient();
                        java.net.http.HttpResponse<String> r = http.send(
                                java.net.http.HttpRequest.newBuilder(java.net.URI.create(packUrl)).build(),
                                java.net.http.HttpResponse.BodyHandlers.ofString());
                        if (r.statusCode() == 200) {
                            java.nio.file.Files.writeString(new File(gameDir, "topcraft-pack.toml").toPath(), r.body());
                            log.println("Version del pack guardada.");
                        }
                    } catch (Exception ex) {
                        log.println("No se pudo guardar la version del pack: " + ex);
                    }
                }
            }
        } catch (Throwable t) {
            if (log != null) { log.println("Error: " + t); t.printStackTrace(log); }
        }
        try {
            if (gameDir != null) applyDefaults(gameDir, log);
        } catch (Throwable t) {
            if (log != null) { log.println("Error copiando la configuración por defecto: " + t); }
        } finally {
            if (log != null) log.close();
        }
    }
}
