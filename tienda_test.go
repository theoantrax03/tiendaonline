package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestRegistroValidaCorreoNormalizado(t *testing.T) {
	inicial := []usuario{{correo: "ana@example.com"}}
	if err := validarCuenta(inicial, "Ana", " ANA@EXAMPLE.COM ", "Prueba123"); err == nil {
		t.Fatal("se permitió un correo duplicado")
	}
	if err := validarCuenta(inicial, "Luis", "sin-arroba", "Prueba123"); err == nil {
		t.Fatal("se permitió un correo inválido")
	}
	nuevos := agregarUsuario(inicial, " Luis ", " LUIS@example.com ", cliente, credencial{})
	if len(inicial) != 1 || len(nuevos) != 2 || nuevos[1].correo != "luis@example.com" {
		t.Fatal("registro incorrecto")
	}
}

func TestCatalogoEdicionYDesactivacion(t *testing.T) {
	productos := []producto{{id: 1, nombre: "Camisa Oxford", categoria: "Camisas", centavos: 2999, activo: true}}
	original := slices.Clone(productos)
	if err := validarProducto("Camisa", "Camisas", 0); err == nil {
		t.Fatal("se permitió un precio inválido")
	}
	editados, existe := editarProducto(productos, 1, "Camisa Oxford Azul", "Camisas", 3900)
	if !existe || editados[0].centavos != 3900 || !slices.Equal(productos, original) {
		t.Fatal("edición incorrecta o mutación del catálogo original")
	}
	if len(consultarCatalogo(editados, " OXFORD ", "CAMISAS")) != 1 {
		t.Fatal("fallaron los filtros")
	}
	desactivados, existe := desactivarProducto(editados, 1)
	if !existe || len(consultarCatalogo(desactivados, "oxford", "")) != 0 || !editados[0].activo {
		t.Fatal("desactivación incorrecta o mutación del catálogo original")
	}
}

func TestConsolaUsuariosCatalogoYPermisos(t *testing.T) {
	lineas := []string{
		"Admin Demo", "admin@example.com", "AdminDemo24",
		"5",
		"1", "Ana Demo", "ana@example.com", "AnaDemo24",
		"2", "ana@example.com", "Incorrecta24",
		"2", " ANA@example.com ", "AnaDemo24",
		"7",
		"3",
		"2", "admin@example.com", "AdminDemo24",
		"5", "Polo Demo", "Polos", "2599",
		"6", "3", "Polo Demo Azul", "Polos", "2699",
		"4", "polo demo", "Polos",
		"7", "3",
		"4", "polo demo", "Polos",
		"8",
		"0",
	}
	var salida bytes.Buffer
	if err := ejecutar(strings.NewReader(strings.Join(lineas, "\n")+"\n"), &salida); err != nil {
		t.Fatal(err)
	}
	texto := salida.String()
	for _, esperado := range []string{
		"Cuenta creada con rol cliente.", "Credenciales incorrectas.", "Sesión iniciada como cliente.",
		"Sesión iniciada como administrador.", "Producto creado.", "Producto editado.",
		"Polo Demo Azul | Polos | USD 26.99 | activo", "Producto desactivado.",
		"No hay productos que coincidan.", "Polo Demo Azul | Polos | USD 26.99 | inactivo", "Hasta luego.",
	} {
		if !strings.Contains(texto, esperado) {
			t.Errorf("falta la salida %q", esperado)
		}
	}
	if strings.Count(texto, "Operación reservada al administrador.") != 2 {
		t.Error("no se bloquearon las operaciones del visitante y del cliente")
	}
}
