package main

import "slices"

// catalogoTienda conserva los productos y aplica las reglas de cada cambio.
type catalogoTienda struct {
	productos []producto
}

func (c *catalogoTienda) consultar(nombre, categoria string) []producto {
	return consultarCatalogo(c.productos, nombre, categoria)
}

func (c *catalogoTienda) listar() []producto {
	return slices.Clone(c.productos)
}

func (c *catalogoTienda) crear(nombre, categoria string, precio int) error {
	if err := validarProducto(nombre, categoria, precio); err != nil {
		return err
	}
	c.productos = agregarProducto(c.productos, nombre, categoria, precio)
	return nil
}

func (c *catalogoTienda) editar(id int, nombre, categoria string, precio int) error {
	if err := validarProducto(nombre, categoria, precio); err != nil {
		return err
	}
	actualizados, existe := editarProducto(c.productos, id, nombre, categoria, precio)
	if !existe {
		return errProductoInexistente
	}
	c.productos = actualizados
	return nil
}

func (c *catalogoTienda) desactivar(id int) error {
	actualizados, existe := desactivarProducto(c.productos, id)
	if !existe {
		return errProductoInexistente
	}
	c.productos = actualizados
	return nil
}
