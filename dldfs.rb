class Dldfs < Formula
  desc "Blazing-fast multi-connection downloader"
  homepage "https://github.com/Mark-0731/dldfs-cli"
  version "1.0.1"

  if OS.mac? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_amd64.tar.gz"
    sha256 "ebc380940f37c3d7ce82e5f11b278c21c61f26c31a5599278fe65398bd5f6f1e"
  elsif OS.mac? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_arm64.tar.gz"
    sha256 "efe1f6a60e11d2a398e0c8f4e31223338bb399a5c7b6ef57c175bad37c3a76d2"
  elsif OS.linux? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_amd64.tar.gz"
    sha256 "e68b3c8a55d88cb5711cd3339d28c57946f2e2be69a8785ce50f674c300c055d"
  elsif OS.linux? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_arm64.tar.gz"
    sha256 "c65bb19a2bc645a7309e230addc5a276ca184e7f93a3ae5db7acde35eecfa670"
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