package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type consola struct {
	entrada      *bufio.Scanner
	salida       io.Writer
	usuarios     []usuario
	catalogo     catalogoTienda
	sesion       usuario
	credenciales gestorCredenciales
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "web" {
		if err := servirWeb(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := ejecutar(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error de lectura:", err)
		os.Exit(1)
	}
}

func ejecutar(entrada io.Reader, salida io.Writer) error {
	c := consola{
		entrada:      bufio.NewScanner(entrada),
		salida:       salida,
		credenciales: autenticadorPBKDF2{},
		catalogo: catalogoTienda{productos: []producto{
			{id: 1, nombre: "Camisa Oxford", categoria: "Camisas", centavos: 2999, activo: true},
			{id: 2, nombre: "Suéter trenzado", categoria: "Suéteres", centavos: 4500, activo: true},
		}},
	}
	c.mostrar("TiendaOnline · Sistema de gestión de comercio electrónico")
	c.mostrar("Configura la cuenta administradora para esta ejecución.")
	for len(c.usuarios) == 0 {
		if !c.registrar(administrador) {
			return c.entrada.Err()
		}
	}
	for {
		c.mostrar("\nSesión: %s", c.perfilActual())
		c.mostrar("1. Registrar cliente   2. Iniciar sesión   3. Cerrar sesión")
		c.mostrar("4. Consultar catálogo  5. Crear producto  6. Editar producto")
		c.mostrar("7. Desactivar producto 8. Ver todos los productos  0. Salir")
		opcion, ok := c.leer("Opción: ")
		if !ok {
			return c.entrada.Err()
		}
		switch strings.TrimSpace(opcion) {
		case "0":
			c.mostrar("Hasta luego.")
			return nil
		case "1":
			if !c.registrar(cliente) {
				return c.entrada.Err()
			}
		case "2":
			if !c.iniciarSesion() {
				return c.entrada.Err()
			}
		case "3":
			c.sesion = usuario{}
			c.mostrar("Sesión cerrada.")
		case "4":
			if !c.consultar() {
				return c.entrada.Err()
			}
		case "5", "6", "7", "8":
			if c.sesion.rol != administrador {
				c.mostrar("Operación reservada al administrador.")
				continue
			}
			if !c.administrar(strings.TrimSpace(opcion)) {
				return c.entrada.Err()
			}
		default:
			c.mostrar("Opción inválida.")
		}
	}
}

func (c *consola) mostrar(formato string, args ...any) {
	fmt.Fprintf(c.salida, formato+"\n", args...)
}

func (c *consola) leer(etiqueta string) (string, bool) {
	fmt.Fprint(c.salida, etiqueta)
	if !c.entrada.Scan() {
		fmt.Fprintln(c.salida)
		return "", false
	}
	return c.entrada.Text(), true
}

func (c *consola) leerCampos(etiquetas ...string) ([]string, bool) {
	valores := make([]string, 0, len(etiquetas))
	for _, etiqueta := range etiquetas {
		valor, ok := c.leer(etiqueta)
		if !ok {
			return nil, false
		}
		valores = append(valores, valor)
	}
	return valores, true
}

func (c *consola) perfilActual() string {
	if c.sesion.rol == "" {
		return "visitante"
	}
	return fmt.Sprintf("%s (%s)", c.sesion.nombre, c.sesion.rol)
}

func (c *consola) registrar(perfil rol) bool {
	valores, ok := c.leerCampos("Nombre: ", "Correo: ", "Contraseña (usa una de prueba): ")
	if !ok {
		return false
	}
	nombre, correo, clave := valores[0], valores[1], valores[2]
	if err := validarCuenta(c.usuarios, nombre, correo, clave); err != nil {
		c.mostrar("Registro rechazado: %s.", err)
		return true
	}
	datos, err := c.credenciales.crear(clave)
	if err != nil {
		c.mostrar("No se pudo preparar la credencial: %s.", err)
		return true
	}
	c.usuarios = agregarUsuario(c.usuarios, nombre, correo, perfil, datos)
	c.mostrar("Cuenta creada con rol %s.", perfil)
	return true
}

func (c *consola) iniciarSesion() bool {
	valores, ok := c.leerCampos("Correo: ", "Contraseña: ")
	if !ok {
		return false
	}
	candidato, existe := buscarUsuario(c.usuarios, valores[0])
	if !existe || !c.credenciales.verificar(candidato.clave, valores[1]) {
		c.mostrar("Credenciales incorrectas.")
		return true
	}
	c.sesion = candidato
	c.mostrar("Sesión iniciada como %s.", candidato.rol)
	return true
}

func (c *consola) consultar() bool {
	valores, ok := c.leerCampos("Nombre (Enter para todos): ", "Categoría (Enter para todas): ")
	if !ok {
		return false
	}
	c.listar(c.catalogo.consultar(valores[0], valores[1]))
	return true
}

func (c *consola) listar(productos []producto) {
	if len(productos) == 0 {
		c.mostrar("No hay productos que coincidan.")
		return
	}
	for _, item := range productos {
		estado := "activo"
		if !item.activo {
			estado = "inactivo"
		}
		c.mostrar("%d | %s | %s | USD %d.%02d | %s", item.id, item.nombre, item.categoria, item.centavos/100, item.centavos%100, estado)
	}
}

func (c *consola) administrar(opcion string) bool {
	if opcion == "8" {
		c.listar(c.catalogo.listar())
		return true
	}
	id := 0
	if opcion != "5" {
		texto, ok := c.leer("ID del producto: ")
		if !ok {
			return false
		}
		var err error
		id, err = strconv.Atoi(strings.TrimSpace(texto))
		if err != nil || id <= 0 {
			c.mostrar("ID inválido.")
			return true
		}
	}
	if opcion == "7" {
		if err := c.catalogo.desactivar(id); err != nil {
			c.mostrar("Producto rechazado: %s.", err)
			return true
		}
		c.mostrar("Producto desactivado.")
		return true
	}
	valores, ok := c.leerCampos("Nombre: ", "Categoría: ", "Precio en centavos (ejemplo: 2999): ")
	if !ok {
		return false
	}
	precio, err := strconv.Atoi(strings.TrimSpace(valores[2]))
	if err != nil {
		c.mostrar("El precio debe ser un entero positivo en centavos.")
		return true
	}
	if opcion == "5" {
		if err := c.catalogo.crear(valores[0], valores[1], precio); err != nil {
			c.mostrar("Producto rechazado: %s.", err)
			return true
		}
		c.mostrar("Producto creado.")
		return true
	}
	if err := c.catalogo.editar(id, valores[0], valores[1], precio); err != nil {
		c.mostrar("Producto rechazado: %s.", err)
		return true
	}
	c.mostrar("Producto editado.")
	return true
}
