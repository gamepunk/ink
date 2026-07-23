class InkCli < Formula
  desc "E-reader CLI toolkit: highlights, screensavers, conversion, and maintenance"
  homepage "https://inksky.org"
  url "https://github.com/gamepunk/ink-cli/archive/refs/tags/v0.1.0.tar.gz"
  sha256 "REPLACE_WITH_ACTUAL_SHA256_AFTER_RELEASE"
  license "MIT"
  version "0.1.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/gamepunk/ink-cli/releases/download/v0.1.0/ink_darwin_arm64.tar.gz"
      sha256 "REPLACE_WITH_SHA256"
    else
      url "https://github.com/gamepunk/ink-cli/releases/download/v0.1.0/ink_darwin_amd64.tar.gz"
      sha256 "REPLACE_WITH_SHA256"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/gamepunk/ink-cli/releases/download/v0.1.0/ink_linux_arm64.tar.gz"
      sha256 "REPLACE_WITH_SHA256"
    else
      url "https://github.com/gamepunk/ink-cli/releases/download/v0.1.0/ink_linux_amd64.tar.gz"
      sha256 "REPLACE_WITH_SHA256"
    end
  end

  def install
    bin.install "ink"
  end

  test do
    assert_match "Parse highlights", shell_output("#{bin}/ink --help")
  end
end
