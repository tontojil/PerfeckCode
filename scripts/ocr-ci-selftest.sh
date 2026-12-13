#!/bin/bash
# Selftest de OpenCodeReview.
#
# Este archivo contiene fallos INTENCIONALES para comprobar que la revisión
# automática los detecta y comenta. No debe fusionarse.

TARGET=$1

echo "Limpiando $TARGET"
rm -rf $TARGET

cp -r ./config /etc/perfeckcode

echo "Listo"
