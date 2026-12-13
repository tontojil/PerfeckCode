---
name: redes-packet-tracer
description: "Automatiza Cisco Packet Tracer por MCP: describe una red en lenguaje normal y genera, valida y despliega topologias (OSPF, EIGRP, VLAN, DHCP, ACL, NAT) mas examenes .pka para CCNA. Usela cuando pidan crear, revisar, verificar o calificar una red en Packet Tracer. (cisco, packet tracer, redes, CCNA, topologia)"
---

<!-- Fuente upstream: Mats2208/MCP-Packet-Tracer, paquete packet-tracer-mcp v0.12.0 MIT, sync 2026-11-30. Repo: https://github.com/Mats2208/MCP-Packet-Tracer -->

# Redes Packet Tracer

Adapta a este sistema el servidor MCP de Mats2208: su agente planifica la red,
la valida, la corrige solo, genera el IOS y la despliega en vivo en Cisco Packet
Tracer, despues la verifica con ping real. Incluye PKA Builder para armar y
calificar examenes `.pka` de CCNA. En caso de conflicto con el pedido del
usuario, manda el pedido.

## Cuando usar

- Crear o modificar una topologia en Packet Tracer desde una frase ("3 routers en triangulo con OSPF, una LAN con 2 PC detras de cada uno, y DHCP").
- Verificar una red viva: ping real, tabla de rutas, vecinos OSPF, VLAN, ACL, NAT, leases DHCP.
- Abrir, revisar o calificar un `.pka`, o construir un examen nuevo con instrucciones y puntaje.
- Explicar que pasa con un paquete: PDU, modo simulacion y bitacora de decision por capa.
- NO la use para redes reales en produccion ni equipos fisicos: esto solo maneja el simulador Packet Tracer.
- NO la use si el servidor MCP no esta registrado ni la extension instalada: primero complete la activacion de abajo.

## Relacion con la skill upstream `packet-tracer`

El paquete trae su propia skill y se instala con `install-skill` en
`~/.claude/skills/packet-tracer`. Esta skill (`redes-packet-tracer`) no colisiona
con ella: es la guia de activacion y uso dentro de PerfeckCode. Una vez instalada
la upstream, ambas conviven; los nombres de herramientas `pt_*` los provee el
servidor MCP, no este archivo.

## Requisitos

- Cisco Packet Tracer 8.2 o superior instalado (verificado en este PC: 8.2.2).
- `uv` instalado (trae su propio Python; no toca el Python del sistema). Sin `uv`
  en el PATH, el servidor MCP no arranca.
- Windows: la carpeta `extensions` de Packet Tracer exige administrador una vez,
  y el extra `[ui]` habilita modo UI y el asistente de examenes.
- Servidor MCP registrado en `opencode.jsonc` (en este repo el bloque ya viene
  activo en `opencode-v1/`, `opencode-v2/` y `opencode/`; en otra maquina, copia
  ese bloque) y sesion reiniciada.

## Activacion en este sistema (una vez por PC)

1. Instale `uv` (PowerShell, pide confirmacion antes de ejecutar):
   `powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"`
   Verifique con `uvx --version`. Si no lo ve en la misma sesion, use la ruta
   completa `%USERPROFILE%\.local\bin\uvx.exe`.
2. Verifique el servidor MCP: en `~/.config/opencode/opencode.jsonc` el bloque
   `packet-tracer` dentro de `mcp` ya viene activo en este repo (si instalas desde
   cero, copia el bloque desde `opencode-v1/opencode.jsonc`) y reinicie opencode.
   En Windows el comando lleva el extra `[ui]`:
   `["uvx", "--from", "packet-tracer-mcp[ui]", "packet-tracer-mcp", "--stdio"]`.
3. Instale la skill upstream (obligatoria en la practica; sin ella el agente
   adivina modelos, puertos y nombres de API):
   `uvx --from "packet-tracer-mcp[ui]" packet-tracer-mcp install-skill`
   Destino: `~/.claude/skills/packet-tracer`. Reinicie la sesion del agente.
   Ojo: `install.ps1` reemplaza `~/.claude/skills` completa con la del repo;
   despues de cada reinstalacion repita este paso 3.
4. Instale la extension de despliegue en vivo: descargue `MCP-Control-Center.pts`
   de Releases y copielo a `C:\Program Files\Cisco Packet Tracer <version>\extensions\MCPControlCenter\`
   (requiere administrador; alternativa sin admin: Extension -> Scripting ->
   Configure PT Script Modules -> Add...). Al abrir Packet Tracer confirme
   "MCP-Control-Center ... enable?" con Yes. Extension V5 o superior es obligatoria.
5. Verifique: llame `pt_bridge_status` (puente activo y conectado) y pruebe con
   "crea una red de 1 switch y 2 PC, desplegala y haz ping entre los PC".

## Herramientas clave del servidor

| Grupo | Herramientas |
|---|---|
| Construir | `pt_full_build`, `pt_plan_topology`, `pt_validate_plan`, `pt_fix_plan`, `pt_live_deploy` |
| Direccionamiento | `pt_configure_dhcp_server`, `dual_stack=True` (IPv6) |
| Ruteo | Estatica, OSPF, EIGRP, RIP, `pt_apply_hsrp`, `pt_apply_bgp`, `pt_apply_qos` |
| Switching | `pt_apply_vlan`, `pt_apply_stp`, `pt_apply_port_security`, `pt_apply_etherchannel`, `pt_wireless_ap` |
| Voz | `pt_apply_voice` (CME en 2811 con telefonos 7960) |
| Seguridad | `pt_apply_acl`, `pt_apply_nat`, `pt_apply_hardening`, `pt_audit_security` |
| Dentro del equipo | `pt_cli`, `pt_host_command`, `pt_server_*`, `pt_web_browser` |
| Verificar | `pt_verify_connectivity`, `pt_health_check`, `pt_diff`, `pt_inspect_ports`, `pt_read_routes`, `pt_read_ospf` |
| Explicar | `pt_send_pdu`, `pt_simulation_mode`, `pt_simulation_step`, `pt_read_packet_trace` |
| Examenes PKA | `pt_activity_create_exam`, `pt_activity_check`, `pt_activity_open`, `pt_activity_*` |
| Documentar | `pt_screenshot`, `pt_add_note`, `pt_save_project`, `pt_backup_config`, `pt_export` |

## Seguridad (resumen operativo)

- El puente HTTP solo escucha en loopback y cada llamada lleva token por maquina;
  versiones anteriores a v0.6.0 con puente sin autenticar son vulnerables y no
  tienen configuracion segura: actualice servidor y extension juntos.
- `pt_send_raw` ejecuta JavaScript arbitrario dentro de Packet Tracer por diseno
  (valvula de escape para explorar la API). Uselo solo con autorizacion explicita
  y nunca con contenido pegado de paginas no confiables.
- Reporte vulnerabilidades por aviso privado en GitHub, no como issue publico.

## Checklist antes de declarar listo

- [ ] `pt_bridge_status` dice puente activo y conectado.
- [ ] Plan validado (`pt_validate_plan`) antes del despliegue en vivo.
- [ ] Ping real verificado con `pt_verify_connectivity`, no solo "se ve bien".
- [ ] Sin lineas IOS rechazadas pendientes (cada `pt_cli` reporta las suyas).
- [ ] `.pkt` guardado y, si aplica, `.pka` calificado item por item.

## Referencias

- Repo y docs: https://github.com/Mats2208/MCP-Packet-Tracer y https://mats2208.github.io/MCP-Packet-Tracer/
- Instalacion para agentes: `llms-install.md` del repo upstream.
- Referencia de las 111 herramientas: https://mats2208.github.io/MCP-Packet-Tracer/tools/
- Licencia upstream: MIT (Mats2208).
