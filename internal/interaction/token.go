package interaction

const CampusSettingsURL = "https://aulavirtual.espol.edu.ec/profile/settings"

const TokenGuide = `Consulta tus materias, actividades, fechas de entrega y rúbricas en modo de solo lectura.
Poli usa tu token para conectarse directamente desde tu equipo a Aula Virtual Espol. No lo envía a servidores de PoliHarness ni a proveedores de IA.

` + CampusSettingsURL + `
1. En Integraciones aprobadas, elige Nuevo token de acceso.
2. En Propósito, escribe PoliHarness.
3. Para crearlo sin vencimiento, deja la fecha y la hora en blanco.
4. Genera el token, cópialo y pégalo aquí.

Nunca introduzcas tu contraseña institucional.`
