# frozen_string_literal: true

# Plantilla de fórmula Homebrew para perfeckcode.
#
# Los campos `version` y `sha256` se rellenan/actualizan a mano en cada release,
# tomando los digests del `checksums.txt` del release (ver
# packaging/homebrew/README.md para el procedimiento).
# Esta fórmula NO se instala con `brew install ./perfeckcode.rb` de forma
# estable: debe publicarse en un tap. El tap es `tontojil/homebrew-perfeckcode`;
# instalar vía Homebrew requiere ese tap.
class Perfeckcode < Formula
  desc "Instalador de PerfeckCode (agentes, skills y reglas para Claude Code, Codex, OpenCode y Antigravity)"
  homepage "https://github.com/tontojil/perfeckcode"
  version "0.1.0"
  license "MIT"

  # Los nombres de asset deben coincidir con el contrato de GoReleaser
  # (.goreleaser.yaml): perfeckcode_<os>_<arch>.tar.gz, siempre .tar.gz en
  # darwin/linux (el .zip es solo Windows y Homebrew no lo consume).
  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_darwin_arm64.tar.gz"
      # sha256 de perfeckcode_darwin_arm64.tar.gz (verificado contra checksums.txt del release).
      sha256 "7cf274195fd0c6ff47330608875a9a886c326447a871b62819e86b3cb3661553"
    else
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_darwin_amd64.tar.gz"
      # sha256 de perfeckcode_darwin_amd64.tar.gz (verificado contra checksums.txt del release).
      sha256 "4da585e6a3898054212cf301459227ed3dca364bba7caccd67938953a2016a0e"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_linux_arm64.tar.gz"
      # sha256 de perfeckcode_linux_arm64.tar.gz (verificado contra checksums.txt del release).
      sha256 "0a78dcb8e21c27518d9945237a1daf90622f1b7b78105b6246e4eb62de95f51b"
    else
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_linux_amd64.tar.gz"
      # sha256 de perfeckcode_linux_amd64.tar.gz (verificado contra checksums.txt del release).
      sha256 "9db4f0e3751f9a9c65fe93d02a6371f58e147bda4ab7b587896764ff8e2e6e64"
    end
  end

  # El binario va en la raíz del archivo (contrato de .goreleaser.yaml).
  # Los archivos README.md y LICENSE del archivo quedan fuera de bin/ y
  # Homebrew los descarta al instalar.
  def install
    bin.install "perfeckcode"
  end

  test do
    # `perfeckcode version` imprime `perfeckcode <versión>`; el binario es
    # estático (CGO_ENABLED=0) así que no depende de nada del sistema.
    assert_match version.to_s, shell_output("#{bin}/perfeckcode version")
  end
end
