package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
)

type credencial struct {
	sal  [16]byte
	hash []byte
}

// gestorCredenciales permite que la consola use la autenticación sin depender de sus detalles.
type gestorCredenciales interface {
	crear(string) (credencial, error)
	verificar(credencial, string) bool
}

type autenticadorPBKDF2 struct{}

var _ gestorCredenciales = autenticadorPBKDF2{}

func derivarClave(clave string, sal [16]byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, clave, sal[:], 600000, 32)
}

func (autenticadorPBKDF2) crear(clave string) (credencial, error) {
	var datos credencial
	if _, err := rand.Read(datos.sal[:]); err != nil {
		return credencial{}, err
	}
	var err error
	datos.hash, err = derivarClave(clave, datos.sal)
	return datos, err
}

func (autenticadorPBKDF2) verificar(datos credencial, clave string) bool {
	if len(clave) < 8 || len(clave) > 128 {
		return false
	}
	hash, err := derivarClave(clave, datos.sal)
	return err == nil && hashesIguales(datos.hash, hash)
}
