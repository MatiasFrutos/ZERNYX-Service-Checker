# ZERNYX Service Checker

Herramienta de consola desarrollada en Go para verificar disponibilidad de servicios web, APIs, páginas y endpoints.

## Descripción

ZERNYX Service Checker permite cargar una lista de URLs desde un archivo `urls.txt`, verificar si responden correctamente, medir el tiempo de respuesta y generar un reporte `.txt`.

## Funciones

- Lectura de URLs desde `urls.txt`
- Verificación HTTP GET
- Detección de estado OK / OK lento / DOWN
- Medición de tiempo de respuesta
- Reporte automático en carpeta `reports`
- Ejecutable portable para Windows

## Estructura

```txt
ZERNYX-Service-Checker/
├─ main.go
├─ urls.txt
├─ reports/
└─ README.md

MATIAS FRUTOS  - ZERNYX