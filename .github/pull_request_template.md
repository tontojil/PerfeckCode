## Qué cambia

<!-- Una unidad revisable. Base obligatoria: develop (main es producción final). -->

## Tipo

- [ ] feat (nueva funcionalidad)
- [ ] fix (corrección)
- [ ] refactor / docs / ci

## Verificación (pegar comandos corridos, no intenciones)

- [ ] `go vet ./... && go test ./...`
- [ ] `perfeckcode verify` (y `doctor --installed` si tocó el instalador)
- [ ] `bun test internal/assets/opencode/v2/tests` si tocó el perfil V2
- [ ] Si agregó agentes/skills/comandos/hooks: actualizó `catalog.Expected` + `contracts/manifest.json` + `skill-registry.md` + conteos del README

## Revisión

- [ ] Sin secretos ni rutas de usuario reales (`settings.json` jamás va al repo)
- [ ] Commits Conventional Commits, sin huella de IA
- [ ] La ayuda/README quedan alineados con el comportamiento real
