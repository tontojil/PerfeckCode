# frozen_string_literal: true

# Plantilla de fórmula Homebrew para perfeckcode.
#
# Los campos `version`, `url` y `sha256` son PLACEHOLDERS que se rellenan en
# cada release (ver packaging/homebrew/README.md para el procedimiento).
# Esta fórmula NO se instala con `brew install ./perfeckcode.rb` de forma
# estable: debe publicarse en un tap. El tap sugerido es
# `tontojil/homebrew-perfeckcode`, pero es un placeholder: el dueño del repo
# debe crearlo antes de que `brew install <tap>/perfeckcode` funcione.
class Perfeckcode < Formula
  desc "Instalador de PerfeckCode (agentes, skills y reglas para Claude Code, Codex, OpenCode y Antigravity)"
  homepage "https://github.com/tontojil/perfeckcode"
  # PLACEHOLDER: fijar a la versión del tag publicado (sin la "v" inicial).
  version "0.0.0"
  license "MIT"

  # Los nombres de asset deben coincidir con el contrato de GoReleaser
  # (.goreleaser.yaml): perfeckcode_<os>_<arch>.tar.gz, siempre .tar.gz en
  # darwin/linux (el .zip es solo Windows y Homebrew no lo consume).
  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_darwin_arm64.tar.gz"
      # PLACEHOLDER: sha256 de perfeckcode_darwin_arm64.tar.gz (ver checksums.txt del release).
      sha256 "PLACEHOLDER_SHA256_DARWIN_ARM64"
    else
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_darwin_amd64.tar.gz"
      # PLACEHOLDER: sha256 de perfeckcode_darwin_amd64.tar.gz (ver checksums.txt del release).
      sha256 "PLACEHOLDER_SHA256_DARWIN_AMD64"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_linux_arm64.tar.gz"
      # PLACEHOLDER: sha256 de perfeckcode_linux_arm64.tar.gz (ver checksums.txt del release).
      sha256 "PLACEHOLDER_SHA256_LINUX_ARM64"
    else
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_linux_amd64.tar.gz"
      # PLACEHOLDER: sha256 de perfeckcode_linux_amd64.tar.gz (ver checksums.txt del release).
      sha256 "PLACEHOLDER_SHA256_LINUX_AMD64"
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
