package dev.aisdlc.modules;

import com.tngtech.archunit.ArchConfiguration;
import com.tngtech.archunit.core.domain.Dependency;
import com.tngtech.archunit.core.domain.JavaClass;
import com.tngtech.archunit.core.domain.JavaClasses;
import com.tngtech.archunit.core.domain.SourceCodeLocation;
import com.tngtech.archunit.core.importer.ClassFileImporter;
import java.io.BufferedWriter;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.TreeSet;
import java.util.stream.Stream;

/** Emits application dependencies and direct references to selected external packages. */
public final class CollectDependencies {
    private static final String EXTERNAL = "--external=";

    public static void main(String[] args) throws IOException {
        Path output = Path.of(args[0]);
        List<Path> directories = new ArrayList<>();
        Set<String> names = new TreeSet<>();
        Set<String> external = new HashSet<>();
        for (int i = 1; i < args.length; i++) {
            if (args[i].startsWith(EXTERNAL)) {
                external.add(args[i].substring(EXTERNAL.length()));
                continue;
            }
            Path dir = Path.of(args[i]);
            directories.add(dir);
            try (Stream<Path> files = Files.walk(dir)) {
                for (Path file : (Iterable<Path>) files.filter(p -> p.toString().endsWith(".class"))::iterator) {
                    String relative = dir.relativize(file).toString().replace(dir.getFileSystem().getSeparator(), ".");
                    if (relative.equals("module-info.class")) continue;
                    String name = relative.substring(0, relative.length() - ".class".length());
                    if (!names.add(name)) throw new IOException("Duplicate JVM class " + name + " at " + file);
                }
            }
        }
        if (names.isEmpty()) throw new IOException("No production JVM classes in the selected Gradle projects");
        ArchConfiguration.get().setResolveMissingDependenciesFromClassPath(false);
        JavaClasses classes = new ClassFileImporter().importPaths(directories);
        // Importers can skip unreadable bytecode. Verify every input before reporting success.
        for (String name : names) {
            if (!classes.contain(name)) throw new IOException("ArchUnit could not import " + name);
        }
        Files.createDirectories(output.getParent());
        Path temporary = Files.createTempFile(output.getParent(), "dependencies-", ".tmp");
        try {
            write(temporary, names, classes, external);
            Files.move(temporary, output, StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE);
        } finally {
            Files.deleteIfExists(temporary);
        }
    }

    private static boolean selectedPackage(String pkg, Set<String> external) {
        while (!pkg.isEmpty()) {
            if (external.contains(pkg)) return true;
            int dot = pkg.lastIndexOf('.');
            if (dot < 0) break;
            pkg = pkg.substring(0, dot);
        }
        return false;
    }

    private static void write(Path file, Set<String> names, JavaClasses classes, Set<String> external) throws IOException {
        Set<String> application = new HashSet<>(names);
        long count = 0;
        try (BufferedWriter out = Files.newBufferedWriter(file, StandardCharsets.UTF_8)) {
            row(out, "sdd-archunit", "1");
            for (String name : names) row(out, "class", name, classes.get(name).getPackageName());
            for (String name : names) {
                JavaClass origin = classes.get(name);
                List<Dependency> dependencies = new ArrayList<>(origin.getDirectDependenciesFromSelf());
                dependencies.sort(null);
                for (Dependency dep : dependencies) {
                    JavaClass target = dep.getTargetClass();
                    boolean local = application.contains(target.getName());
                    // ArchUnit also emits a dependency on the component class for array types.
                    if (!local && (external.isEmpty() || target.isArray() || !selectedPackage(target.getPackageName(), external))) continue;
                    SourceCodeLocation at = dep.getSourceCodeLocation();
                    row(out, local ? "dependency" : "external", name, target.getName(), at.getSourceFileName(),
                            Integer.toString(at.getLineNumber()), dep.getDescription());
                    count++;
                }
            }
            row(out, "end", Integer.toString(names.size()), Long.toString(count));
        }
    }

    private static void row(BufferedWriter out, String... fields) throws IOException {
        for (int i = 0; i < fields.length; i++) {
            if (i > 0) out.write(',');
            out.write('"');
            out.write(fields[i].replace("\"", "\"\""));
            out.write('"');
        }
        out.write('\n');
    }
}
