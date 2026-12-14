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
  version "0.1.1"
  license "MIT"

  # Los nombres de asset deben coincidir con el contrato de GoReleaser
  # (.goreleaser.yaml): perfeckcode_<os>_<arch>.tar.gz, siempre .tar.gz en
  # darwin/linux (el .zip es solo Windows y Homebrew no lo consume).
  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_darwin_arm64.tar.gz"
      # sha256 de perfeckcode_darwin_arm64.tar.gz (verificado contra checksums.txt del release).
      sha256 "e20576d578fd8d7c1c13a058213434b51a435c260cfd10b1de9f46af6a9f089b"
    else
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_darwin_amd64.tar.gz"
      # sha256 de perfeckcode_darwin_amd64.tar.gz (verificado contra checksums.txt del release).
      sha256 "f6c4d41c2d18498b39eb74bb1e428352b654111aabfcd77004b6998261cdd261"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_linux_arm64.tar.gz"
      # sha256 de perfeckcode_linux_arm64.tar.gz (verificado contra checksums.txt del release).
      sha256 "380cb362ed41194cce572a8f632c82e8e1d2e467e855033be61e7d92950e9b8a"
    else
      url "https://github.com/tontojil/perfeckcode/releases/download/v#{version}/perfeckcode_linux_amd64.tar.gz"
      # sha256 de perfeckcode_linux_amd64.tar.gz (verificado contra checksums.txt del release).
      sha256 "94dae14eaac5105af0b794f540f35db03959ce751618c747f07284579dd2d724"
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
