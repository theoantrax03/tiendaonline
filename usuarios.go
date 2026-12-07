package main

import (
	"crypto/subtle"
	"errors"
	"net/mail"
	"strings"
)

type rol string

const (
	cliente       rol = "cliente"
	administrador rol = "administrador"
)

type usuario struct {
	nombre string
	correo string
	rol    rol
	clave  credencial
}

func normalizar(texto string) string {
	return strings.ToLower(strings.TrimSpace(texto))
}

func buscarUsuario(usuarios []usuario, correo string) (usuario, bool) {
	correo = normalizar(correo)
	for _, candidato := range usuarios {
		if candidato.correo == correo {
			return candidato, true
		}
	}
	return usuario{}, false
}

func validarCuenta(usuarios []usuario, nombre, correo, clave string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("ingresa un nombre")
	}
	correo = normalizar(correo)
	direccion, err := mail.ParseAddress(correo)
	if err != nil || direccion.Address != correo {
		return errors.New("ingresa un correo válido")
	}
	if _, existe := buscarUsuario(usuarios, correo); existe {
		return errors.New("ese correo ya está registrado")
	}
	if len(clave) < 8 || len(clave) > 128 || strings.TrimSpace(clave) == "" {
		return errors.New("la contraseña debe tener entre 8 y 128 bytes y contener texto")
	}
	return nil
}

func agregarUsuario(usuarios []usuario, nombre, correo string, perfil rol, clave credencial) []usuario {
	nuevo := usuario{nombre: strings.TrimSpace(nombre), correo: normalizar(correo), rol: perfil, clave: clave}
	return append(append([]usuario(nil), usuarios...), nuevo)
}

func hashesIguales(esperado, recibido []byte) bool {
	return subtle.ConstantTimeCompare(esperado, recibido) == 1
}
