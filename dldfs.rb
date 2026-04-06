class Dldfs < Formula
  desc "Blazing-fast multi-connection downloader"
  homepage "https://github.com/Mark-0731/dldfs-cli"
  version "1.0.2"

  if OS.mac? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_amd64.tar.gz"
    sha256 "6227033651bf84fd36dab629fb91ecb3653bf53200588fd932174b11fe1777c3"
  elsif OS.mac? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_arm64.tar.gz"
    sha256 "887362324b11dbbecf2696cb8d31de798dbf0043e62c9168b24dcac00606a372"
  elsif OS.linux? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_amd64.tar.gz"
    sha256 "06ab51afc768e7c3d6379913f19ed8206299830491fc7171b839583f6419bee4"
  elsif OS.linux? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_arm64.tar.gz"
    sha256 "cbee574e33261d14b4d5d3b735aee569960e00ba18544ce3b067f058c7480c37"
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