package main

import (
	"errors"
	"slices"
	"strings"
)

type producto struct {
	id        int
	nombre    string
	categoria string
	centavos  int
	activo    bool
}

type criterioProducto func(producto) bool

var errProductoInexistente = errors.New("no existe un producto con ese ID")

func filtrar(productos []producto, cumple criterioProducto) []producto {
	resultado := make([]producto, 0, len(productos))
	for _, item := range productos {
		if cumple(item) {
			resultado = append(resultado, item)
		}
	}
	return resultado
}

func consultarCatalogo(productos []producto, nombre, categoria string) []producto {
	nombre, categoria = normalizar(nombre), normalizar(categoria)
	activos := filtrar(productos, func(item producto) bool { return item.activo })
	return filtrar(activos, func(item producto) bool {
		return strings.Contains(normalizar(item.nombre), nombre) &&
			(categoria == "" || normalizar(item.categoria) == categoria)
	})
}

func validarProducto(nombre, categoria string, centavos int) error {
	if strings.TrimSpace(nombre) == "" || strings.TrimSpace(categoria) == "" {
		return errors.New("nombre y categoría son obligatorios")
	}
	if centavos <= 0 {
		return errors.New("el precio debe ser un entero positivo en centavos")
	}
	return nil
}

func agregarProducto(productos []producto, nombre, categoria string, centavos int) []producto {
	id := 1
	if len(productos) > 0 {
		id = productos[len(productos)-1].id + 1
	}
	item := producto{id: id, nombre: strings.TrimSpace(nombre), categoria: strings.TrimSpace(categoria), centavos: centavos, activo: true}
	return append(slices.Clone(productos), item)
}

func transformarProducto(productos []producto, id int, cambio func(producto) producto) ([]producto, bool) {
	// La copia evita que el cambio modifique el catálogo que recibió la función.
	for indice, item := range productos {
		if item.id == id {
			actualizados := slices.Clone(productos)
			actualizados[indice] = cambio(item)
			return actualizados, true
		}
	}
	return productos, false
}

func editarProducto(productos []producto, id int, nombre, categoria string, centavos int) ([]producto, bool) {
	return transformarProducto(productos, id, func(item producto) producto {
		item.nombre = strings.TrimSpace(nombre)
		item.categoria = strings.TrimSpace(categoria)
		item.centavos = centavos
		return item
	})
}

func desactivarProducto(productos []producto, id int) ([]producto, bool) {
	return transformarProducto(productos, id, func(item producto) producto {
		item.activo = false
		return item
	})
}
