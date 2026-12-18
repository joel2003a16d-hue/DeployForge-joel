# DeployForge para Android — prototipo

Este proyecto es una primera adaptación de interfaz para Android (Java nativo).
No es todavía un port completo del motor de despliegue.

## Lo que incluye
- Panel Android con versión y detección básica del dispositivo.
- Consultas informativas de estado y compatibilidad.
- Acción de despliegue bloqueada deliberadamente.

## Limitaciones verificadas del código fuente original
- `internal/engine/engine.go` deja como marcadores las comprobaciones, descargas, ejecución de comandos y health checks.
- `internal/rollback/rollback.go` no crea ni restaura snapshots reales.
- `internal/engine/engine.go` indica que Status es un esqueleto.
- Por eso no sería honesto presentar esto como un instalador/desplegador funcional.

## Cómo generar el APK
1. Instala Android Studio en una computadora.
2. Abre la carpeta `DeployForge_Android` como proyecto.
3. Deja que Gradle sincronice y descargue el Android Gradle Plugin.
4. Ve a **Build > Build Bundle(s) / APK(s) > Build APK(s)**.
5. Android Studio mostrará la ubicación del APK generado.

Requisitos: Android Studio reciente, JDK 17 y Android SDK Platform 35.

## Seguridad
No ejecutes el `Setup.exe` del ZIP. Su README recomienda desactivar el antivirus, lo cual es una señal de alerta. Este prototipo no incluye ni ejecuta ese instalador.
