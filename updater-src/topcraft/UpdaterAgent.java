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

    public static void premain(String args, Instrumentation inst) {
        File gameDir = null;
        PrintWriter log = null;
        try {
            File jar = Paths.get(UpdaterAgent.class.getProtectionDomain()
                    .getCodeSource().getLocation().toURI()).toFile();
            gameDir = jar.getParentFile();
            log = new PrintWriter(new FileWriter(new File(gameDir, "topcraft-updater.log"), false));
            log.println("[" + LocalDateTime.now() + "] TopCraft Updater");
            log.println("Carpeta del juego: " + gameDir);

            String packUrl = (args != null && !args.isBlank()) ? args.trim() : DEFAULT_PACK;
            File bootstrap = new File(gameDir, "packwiz-installer-bootstrap.jar");
            if (!bootstrap.isFile()) {
                log.println("No se encontro " + bootstrap.getName() + ", se omite la actualizacion.");
                return;
            }
            String javaBin = Paths.get(System.getProperty("java.home"), "bin",
                    System.getProperty("os.name").toLowerCase().contains("win") ? "java.exe" : "java").toString();

            ProcessBuilder pb = new ProcessBuilder(javaBin, "-jar", bootstrap.getAbsolutePath(),
                    "-s", "client", "--pack-folder", gameDir.getAbsolutePath(), packUrl);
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
            }
        } catch (Throwable t) {
            if (log != null) { log.println("Error: " + t); t.printStackTrace(log); }
        } finally {
            if (log != null) log.close();
        }
    }
}
