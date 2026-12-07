# TiendaOnline · Aprendizaje Autónomo 2

Sistema individual de Mateo Amangano para Programación Orientada a Objetos 1, UIDE.

## Abrir y ejecutar

Abre en GoLand la carpeta que contiene `go.mod` y selecciona Go 1.24 o posterior. En la terminal del proyecto ejecuta `go run .`. Para comprobarlo ejecuta `go test -v ./...` y `go vet ./...`.

Al iniciar, configura la cuenta administradora. Usa datos de prueba, porque la consola muestra lo que tecleas. Los precios se ingresan en centavos. Por ejemplo, 2999 corresponde a USD 29,99. Los datos se guardan en memoria durante cada ejecución.

## Continuación del plan

| Módulo del Autónomo 1 | Avance implementado |
|---|---|
| Gestión de Usuarios | Registro de cliente con correo único, inicio y cierre de sesión y acceso administrativo por rol. |
| Catálogo de Productos | Consulta pública por nombre y categoría, creación, edición, desactivación lógica y vista administrativa de activos e inactivos. |

El carrito, los pedidos, los pagos y los envíos están fuera del alcance de este avance.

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
