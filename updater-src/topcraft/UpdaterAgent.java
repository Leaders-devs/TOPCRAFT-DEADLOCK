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
 * Ejecuta packwiz-installer-bootstrap para sincronizar la carpeta del juego con el repo.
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
        } finally {
            if (log != null) log.close();
        }
    }
}
