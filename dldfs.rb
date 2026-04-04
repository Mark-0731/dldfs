class Dldfs < Formula
  desc "Blazing-fast multi-connection downloader"
  homepage "https://github.com/Mark-0731/dldfs-cli"
  version "1.0.1"

  if OS.mac? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_amd64.tar.gz"
    sha256 "6e6d498bd42c14db4ba46c84bff8946788732371d6103992eb85be68895cfaf6"
  elsif OS.mac? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_arm64.tar.gz"
    sha256 "db6f0c1ebbf26f2a6a0410e83c7732bfaec696209f14187d4ec8531278b9fb27"
  elsif OS.linux? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_amd64.tar.gz"
    sha256 "73dd120e959ed1520ed68f1dac7dd260bf66a2e66910863c9bfaf303b0b1bc00"
  elsif OS.linux? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_arm64.tar.gz"
    sha256 "cc2a1cf56f60dcf32b484b43967a5e3843f33cdb3ea4548a60601a18414c8a3e"
  end

  def install
    # Homebrew automatically extracts tar.gz
    binary_path = Dir["*"].find { |f| File.executable?(f) && !File.directory?(f) }
    raise "Binary not found in the tarball!" unless binary_path
    chmod 0755, binary_path
    bin.install binary_path => "dldfs"
  end

  test do
    system "#{bin}/dldfs", "--help"
  end
end