# Декларация модулей — `modules.yaml`

`sdd modules lint` читает один `modules.yaml` из корня приложения. Например, продажи могут зависеть от публичного API каталога.

```yaml
basePackage: com.acme.shop
compositionRoot: bootstrap
modules:
  catalog: {exports: [api]}
  sales: {allowedDependencies: [catalog]}
```

В этом примере `sales → catalog.api` разрешена, а ссылка на `catalog.internal` выдаёт `TARGET_NOT_EXPORTED`. Цели за пределами импортированных классов приложения, включая внешние библиотеки, лежат за пределами проверки. При встраивании Kotlin-функций вызов может попасть в класс потребителя, а чтение `const val` может исчезнуть из байткода. Координаты в исходнике берутся из отладочной информации JVM. [Правила вложенности, экспорта, точек сборки и постепенного внедрения](../../../docs/decisions/adr/0003-declarative-module-boundaries.md)

Нарушения попадают в [отчёт проверки границ](report.md).

[Все форматы SDD CLI](../../formats.md).
