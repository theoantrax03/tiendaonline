# TiendaOnline · Proyecto integrador final

Sistema individual de Mateo Amangano para Programación Orientada a Objetos 1, UIDE.

**Fecha de entrega preparada:** 13 de diciembre de 2026.  
**Autor:** Mateo Fernando Amangano Quishpe · Universidad Internacional del Ecuador.  
**Objetivo:** gestionar las cuentas y el catálogo de una tienda de ropa, con acceso público a las prendas activas y administración restringida por rol.

## Servicios web en Go

Con Go 1.24 o posterior, abre una terminal en el directorio de `go.mod`. En PowerShell configura una cuenta de demostración y arranca el servidor:

```powershell
$env:TIENDA_ADMIN_CORREO = "admin@example.com"
$env:TIENDA_ADMIN_CLAVE = Read-Host "Clave local de prueba (8 a 128 bytes)"
go run . web
```

En macOS/Linux exporta esas dos variables con `export` antes de ejecutar el mismo comando. La API usa HTTP local en `http://127.0.0.1:8080`, arranca con el catálogo vacío y conserva los datos en memoria hasta cerrar el proceso. La consola y la API funcionan como modos independientes. Los cuerpos y respuestas de las operaciones usan JSON. Inicia sesión y utiliza el token recibido como `Authorization: Bearer <token>` para las operaciones protegidas.

| Método y ruta | Acceso | Entrada o resultado |
|---|---|---|
| POST /usuarios | Público | nombre, correo y clave. Registra cliente con correo único. |
| POST /sesiones | Público | correo y clave. Devuelve token y rol. |
| DELETE /sesiones/actual | Con sesión | Invalida el token de esa sesión. |
| GET /productos | Público | Devuelve activos. Admite filtros nombre y categoria. |
| POST /productos | Administrador | nombre, categoria y centavos. Devuelve ID creado. |
| PUT /productos/{id} | Administrador | Actualiza nombre, categoria y centavos del producto. |
| DELETE /productos/{id} | Administrador | Desactiva la prenda conservando su registro. |
| GET /admin/productos | Administrador | Muestra activos e inactivos. |

Ejemplo de cuerpo para crear o editar: `{"nombre":"Camisa Oxford","categoria":"Camisas","centavos":2999}`. La consulta pública tras desactivar la única prenda devuelve `[]`. Una solicitud administrativa autenticada como cliente devuelve 403.

## Cronograma de integración

| Unidad | Semanas y actividades del proyecto |
|---|---|
| 1 | S1: elegir el caso y definir el objetivo. S2: delimitar usuarios y catálogo, identificar paquetes y reglas funcionales. |
| 2 | S3: modelar usuarios, productos y roles. S4: implementar registro, sesión y operaciones del catálogo. |
| 3 | S5: encapsular los cambios y separar credenciales mediante una interfaz. S6: manejar errores y probar el flujo completo. |
| 4 | S7: exponer los ocho servicios HTTP y serializar en JSON. S8: comprobar permisos y resultados, presentar y demostrar el proyecto. |

Los materiales finales están en la raíz del repositorio.

## Ejecutar en modo consola

Abre en GoLand la carpeta que contiene `go.mod` y selecciona Go 1.24 o posterior. En la terminal del proyecto ejecuta `go run .`. Para comprobarlo ejecuta `go test -v ./...` y `go vet ./...`.

Al iniciar, configura la cuenta administradora. Usa datos de prueba, porque la consola muestra lo que tecleas. Los precios se ingresan en centavos. Por ejemplo, 2999 corresponde a USD 29,99. Los datos se guardan en memoria durante cada ejecución.

## Módulos del sistema

| Módulo del Autónomo 1 | Avance implementado |
|---|---|
| Gestión de Usuarios | Registro de cliente con correo único, inicio y cierre de sesión y acceso administrativo por rol. |
| Catálogo de Productos | Consulta pública por nombre y categoría, creación, edición, desactivación lógica y vista administrativa de activos e inactivos. |

El carrito, los pedidos, los pagos y los envíos están fuera del alcance implementado.

## Tipos y métodos

| Tipo de Go | Responsabilidad y uso |
|---|---|
| `usuario` | Representa nombre, correo normalizado, rol y credencial. |
| `producto` | Representa identificador, nombre, categoría, precio y estado. |
| `catalogoTienda` | Mantiene un slice de productos. Sus métodos validan y aplican cambios. La consulta administrativa devuelve una copia. |
| `consola` | Lee las opciones, controla la sesión y decide qué acciones habilitar según el rol. |
| `gestorCredenciales` | Interfaz propia que define los métodos de creación y verificación de credenciales. |
| `autenticadorPBKDF2` | Implementa la interfaz de credenciales. La consola usa la interfaz para delegar esas operaciones. |

Go expresa el diseño mediante estructuras y métodos. Los nombres en minúscula limitan el acceso al paquete. Los métodos de `catalogoTienda` centralizan la validación y la modificación de su estado. En `catalogo.go`, `filtrar` recibe una función como criterio y los cambios devuelven una copia del catálogo antes de actualizar el estado.

## Manejo de errores y comprobación

Se rechazan correos duplicados o inválidos, credenciales incorrectas, precios inválidos, identificadores inexistentes y operaciones administrativas ejecutadas por otro rol. Ante una entrada inválida se muestra un mensaje y el menú continúa. El proyecto utiliza paquetes estándar de Go. Las interfaces `io.Reader` y `io.Writer` permiten ejecutar el flujo completo con entradas controladas y capturar sus resultados en una prueba.

La prueba integral recorre registro, rechazo de credenciales, inicio de sesión, permisos, creación, edición, búsqueda y desactivación. Las pruebas unitarias comprueban además la normalización del correo y las actualizaciones del catálogo sin modificar el slice original.

## Material de exposición

- [Presentación final editable](TiendaOnline_Final.pptx)
- [Video de la API con solicitudes y respuestas reales](TiendaOnline_Demostracion.mp4)
- [Guion ejecutable de verificación](demostrar.py). Con el servidor recién iniciado y catálogo vacío, configura las mismas variables de administrador en una segunda terminal y ejecuta `python demostrar.py`. Comprueba ocho servicios y doce solicitudes, incluidas las respuestas 401 y 403.
