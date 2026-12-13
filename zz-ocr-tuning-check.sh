#!/bin/bash
# Archivo temporal de verificación del CI. Se elimina después.

destino=$1
echo "Copiando la configuración a $destino"
cp -r ./config "$destino"
