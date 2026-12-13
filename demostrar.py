"""Ejecutar con Python 3 y la API recién iniciada con el catálogo vacío."""
import json
import os
from urllib.error import HTTPError
from urllib.request import Request, urlopen

BASE = "http://127.0.0.1:8080"
escenas = []


def comprobar(titulo, metodo, ruta, estado, datos=None, token=None):
    cabeceras = {"Content-Type": "application/json"}
    if token:
        cabeceras["Authorization"] = "Bearer " + token
    cuerpo = None if datos is None else json.dumps(datos).encode()
    solicitud = Request(BASE + ruta, cuerpo, cabeceras, method=metodo)
    try:
        respuesta = urlopen(solicitud, timeout=10)
    except HTTPError as error:
        respuesta = error
    with respuesta:
        resultado = json.load(respuesta)
        assert respuesta.status == estado, (ruta, resultado)
    seguro = {k: ("••••••••" if k == "clave" else v) for k, v in (datos or {}).items()}
    visible = resultado.copy()
    if isinstance(visible, dict) and "token" in visible:
        visible["token"] = "[oculto]"
    escenas.append([titulo, metodo + " " + ruta, seguro, estado, visible])
    print(titulo, estado, visible)
    return resultado


def demostrar():
    cliente = {"nombre": "Cliente de prueba", "correo": "cliente@example.com", "clave": "SoloDemo2026"}
    comprobar("Registrar una cuenta de cliente", "POST", "/usuarios", 201, cliente)
    sesion = comprobar("Iniciar sesión como cliente", "POST", "/sesiones", 200, cliente)["token"]
    comprobar("Verificar los permisos del cliente", "GET", "/admin/productos", 403, token=sesion)
    admin = comprobar("Iniciar sesión como administrador", "POST", "/sesiones", 200,
                      {"correo": os.environ["TIENDA_ADMIN_CORREO"], "clave": os.environ["TIENDA_ADMIN_CLAVE"]})["token"]
    prenda = {"nombre": "Camisa Oxford", "categoria": "Camisas", "centavos": 2999}
    identificador = comprobar("Crear la camisa Oxford", "POST", "/productos", 201, prenda, admin)["id"]
    ruta = "/productos/" + str(identificador)
    prenda["centavos"] = 3499
    comprobar("Actualizar el precio a USD 34,99", "PUT", ruta, 200, prenda, admin)
    activos = comprobar("Buscar la prenda por nombre y categoría", "GET", "/productos?nombre=Oxford&categoria=Camisas", 200)
    assert activos[0]["centavos"] == 3499 and activos[0]["activo"]
    comprobar("Retirar la camisa del catálogo", "DELETE", ruta, 200, token=admin)
    assert comprobar("Comprobar la vista del cliente", "GET", "/productos", 200) == []
    historial = comprobar("Consultar el inventario completo", "GET", "/admin/productos", 200, token=admin)
    assert historial[0]["id"] == identificador and not historial[0]["activo"]
    comprobar("Cerrar la sesión administrativa", "DELETE", "/sesiones/actual", 200, token=admin)
    comprobar("Comprobar que el token quedó invalidado", "GET", "/admin/productos", 401, token=admin)


if __name__ == "__main__":
    demostrar()
