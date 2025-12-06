# API REST - Productos

Este es un archivo de prueba para probar Coolify.

## Descripción

API REST simple desarrollada en Go con Gin para gestionar productos. Utiliza almacenamiento en memoria.

## Endpoints

- `POST /products` - Crear producto
- `GET /products` - Obtiene todos los productos
- `GET /products/:id` - Obtener producto por ID
- `PUT /products/:id` - Actualizar producto
- `DELETE /products/:id` - Eliminar producto

## Ejecución Local

```bash
go run main.go
```

El servidor se ejecuta en `http://localhost:8080`

## Docker

### Construir la imagen

```bash
docker build -t api-productos .
```

### Ejecutar el contenedor

```bash
docker run -p 8080:8080 api-productos
```
