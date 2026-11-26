package main

import (
	"fmt"
)

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	fmt.Printf("ID: %d | Nombre: %s | Precio: %.2f | Cantidad: %d\n", p.ID, p.Nombre, p.Precio, p.Cantidad)
	return "Producto: " + p.Nombre
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	fmt.Printf("ID: %d | Nombre: %s | Precio: %.2f | Cantidad: %d | Garantía: %d meses\n",
		e.ID, e.Nombre, e.Precio, e.Cantidad, e.GarantiaMeses)
	return "Electrónico: " + e.Nombre
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	fmt.Printf("ID: %d | Nombre: %s | Precio: %.2f | Cantidad: %d | Fecha de expiración: %s\n",
		a.ID, a.Nombre, a.Precio, a.Cantidad, a.FechaExpiracion)
	return "Alimento: " + a.Nombre
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExpiracion string) Alimento {
	return Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExpiracion,
	}
}

type Inventario struct {
	Productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.Productos = append(inv.Productos, p)
}

func (inv Inventario) ListarProductos() {
	for _, prod := range inv.Productos {
		prod.MostrarInfo()
	}
}

func main() {
	var inventario Inventario

	tablet := NuevoProductoElectronico(1, "Tablet", 999.99, 10, 24)
	pan := NuevoProductoAlimento(2, "Pan", 2.99, 50, "2026-12-31")
	laptop := NuevoProductoElectronico(3, "Laptop", 850.00, 5, 12)
	leche := NuevoProductoAlimento(4, "Leche", 1.50, 20, "2026-12-15")
	audifonos := NuevoProductoElectronico(5, "Audífonos", 45.00, 15, 6)

	inventario.AgregarProducto(tablet)
	inventario.AgregarProducto(pan)
	inventario.AgregarProducto(laptop)
	inventario.AgregarProducto(leche)
	inventario.AgregarProducto(audifonos)

	fmt.Println("=== LISTADO DE PRODUCTOS ===")
	inventario.ListarProductos()
}
