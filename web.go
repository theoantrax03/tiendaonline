package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type apiTienda struct {
	mu           sync.Mutex
	usuarios     []usuario
	catalogo     catalogoTienda
	sesiones     map[string]rol
	credenciales gestorCredenciales
}
type cuentaWeb struct {
	Nombre string
	Correo string
	Clave  string
}
type entradaProducto struct {
	Nombre    string
	Categoria string
	Centavos  int
}
type productoWeb struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Categoria string `json:"categoria"`
	Centavos  int    `json:"centavos"`
	Activo    bool   `json:"activo"`
}

func responder(w http.ResponseWriter, estado int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(valor)
}
func fallo(w http.ResponseWriter, estado int, mensaje string) {
	responder(w, estado, map[string]string{"error": mensaje})
}
func leerJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(&struct{}{}) != io.EOF {
		fallo(w, 400, "Se requiere un objeto JSON válido")
		return false
	}
	return true
}
func (a *apiTienda) rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /usuarios", a.registrar)
	mux.HandleFunc("POST /sesiones", a.ingresar)
	mux.HandleFunc("DELETE /sesiones/actual", a.salir)
	mux.HandleFunc("GET /productos", a.listar)
	mux.HandleFunc("POST /productos", a.admin(a.guardar))
	mux.HandleFunc("PUT /productos/{id}", a.admin(a.guardar))
	mux.HandleFunc("DELETE /productos/{id}", a.admin(a.guardar))
	mux.HandleFunc("GET /admin/productos", a.admin(a.listar))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { a.mu.Lock(); defer a.mu.Unlock(); mux.ServeHTTP(w, r) })
}
func tokenDe(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return token
}
func (a *apiTienda) admin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		perfil, ok := a.sesiones[tokenDe(r)]
		if !ok {
			fallo(w, 401, "Inicia sesión")
			return
		}
		if perfil != administrador {
			fallo(w, 403, "Se requiere rol administrador")
			return
		}
		h(w, r)
	}
}
func (a *apiTienda) registrar(w http.ResponseWriter, r *http.Request) {
	var c cuentaWeb
	if !leerJSON(w, r, &c) {
		return
	}
	if err := validarCuenta(a.usuarios, c.Nombre, c.Correo, c.Clave); err != nil {
		fallo(w, 400, err.Error())
		return
	}
	hash, err := a.credenciales.crear(c.Clave)
	if err != nil {
		fallo(w, 500, "Error al registrar")
		return
	}
	a.usuarios = agregarUsuario(a.usuarios, c.Nombre, c.Correo, cliente, hash)
	responder(w, 201, map[string]string{"correo": normalizar(c.Correo), "rol": string(cliente)})
}
func (a *apiTienda) ingresar(w http.ResponseWriter, r *http.Request) {
	var c cuentaWeb
	if !leerJSON(w, r, &c) {
		return
	}
	u, ok := buscarUsuario(a.usuarios, c.Correo)
	if !ok || !a.credenciales.verificar(u.clave, c.Clave) {
		fallo(w, 401, "Credenciales incorrectas")
		return
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		fallo(w, 500, "Error al iniciar sesión")
		return
	}
	token := hex.EncodeToString(b[:])
	a.sesiones[token] = u.rol
	responder(w, 200, map[string]string{"token": token, "rol": string(u.rol)})
}
func (a *apiTienda) salir(w http.ResponseWriter, r *http.Request) {
	token := tokenDe(r)
	if _, ok := a.sesiones[token]; !ok {
		fallo(w, 401, "Sesión inválida")
		return
	}
	delete(a.sesiones, token)
	responder(w, 200, map[string]string{"estado": "sesión cerrada"})
}
func (a *apiTienda) listar(w http.ResponseWriter, r *http.Request) {
	items := a.catalogo.consultar(r.URL.Query().Get("nombre"), r.URL.Query().Get("categoria"))
	if r.URL.Path == "/admin/productos" {
		items = a.catalogo.listar()
	}
	salida := make([]productoWeb, 0, len(items))
	for _, p := range items {
		salida = append(salida, productoWeb{p.id, p.nombre, p.categoria, p.centavos, p.activo})
	}
	responder(w, 200, salida)
}
func (a *apiTienda) guardar(w http.ResponseWriter, r *http.Request) {
	id := 0
	var err error
	if r.Method != http.MethodPost {
		id, err = strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			fallo(w, 400, "ID inválido")
			return
		}
	}
	var p entradaProducto
	if r.Method != http.MethodDelete && !leerJSON(w, r, &p) {
		return
	}
	estado := 200
	switch r.Method {
	case http.MethodPost:
		err = a.catalogo.crear(p.Nombre, p.Categoria, p.Centavos)
		if err == nil {
			id = a.catalogo.productos[len(a.catalogo.productos)-1].id
		}
		estado = 201
	case http.MethodPut:
		err = a.catalogo.editar(id, p.Nombre, p.Categoria, p.Centavos)
	case http.MethodDelete:
		err = a.catalogo.desactivar(id)
	}
	if errors.Is(err, errProductoInexistente) {
		fallo(w, 404, err.Error())
		return
	}
	if err != nil {
		fallo(w, 400, err.Error())
		return
	}
	responder(w, estado, map[string]int{"id": id})
}
func servirWeb() error {
	correo, clave := os.Getenv("TIENDA_ADMIN_CORREO"), os.Getenv("TIENDA_ADMIN_CLAVE")
	if err := validarCuenta(nil, "Administrador", correo, clave); err != nil {
		return fmt.Errorf("configura TIENDA_ADMIN_CORREO y TIENDA_ADMIN_CLAVE: %w", err)
	}
	a := apiTienda{credenciales: autenticadorPBKDF2{}, sesiones: make(map[string]rol)}
	hash, err := a.credenciales.crear(clave)
	if err != nil {
		return err
	}
	a.usuarios = agregarUsuario(nil, "Administrador", correo, administrador, hash)
	servidor := http.Server{Addr: "127.0.0.1:8080", Handler: a.rutas(), ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("TiendaOnline · http://" + servidor.Addr)
	return servidor.ListenAndServe()
}
