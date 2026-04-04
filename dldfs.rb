class Dldfs < Formula
  desc "Blazing-fast multi-connection CLI downloader"
  homepage "https://github.com/Mark-0731/dldfs-cli"
  version "1.0.0"

  if OS.mac? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/dldfs-cli/releases/download/v1.0.0/dldfs_darwin_amd64.tar.gz"
    sha256 "PUT_SHA256_DARWIN_AMD64_HERE"
  elsif OS.mac? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/dldfs-cli/releases/download/v1.0.0/dldfs_darwin_arm64.tar.gz"
    sha256 "PUT_SHA256_DARWIN_ARM64_HERE"
  elsif OS.linux? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/dldfs-cli/releases/download/v1.0.0/dldfs_linux_amd64.tar.gz"
    sha256 "PUT_SHA256_LINUX_AMD64_HERE"
  elsif OS.linux? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/dldfs-cli/releases/download/v1.0.0/dldfs_linux_arm64.tar.gz"
    sha256 "PUT_SHA256_LINUX_ARM64_HERE"
  end

  def install
    system "tar", "-xzf", cached_download
    bin.install "dldfs"
  end

  test do
    system "#{bin}/dldfs", "--help"
  end
end