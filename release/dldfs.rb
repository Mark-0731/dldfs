class Dldfs < Formula
  desc "Blazing-fast multi-connection downloader"
  homepage "https://github.com/Mark-0731/dldfs-cli"
  version "1.0.1"

  on_macos do
    if Hardware::CPU.intel?
      url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_amd64.tar.gz"
      sha256 "160b92352a1e76e10e0506ae3edf307da96e39f84557a44a07bb0aecfa1d2056"
    elsif Hardware::CPU.arm?
      url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_arm64.tar.gz"
      sha256 "e571f4c9c2a0675599a1624547e856f504ec1f61e17205932dd87699aff5af28"
    end
  end

  on_linux do
    if Hardware::CPU.intel?
      url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_amd64.tar.gz"
      sha256 "f4305bbe942ebe874e67164eb7e92cf8ae00a655db0ffdb5988f584d54115935"
    elsif Hardware::CPU.arm?
      url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_arm64.tar.gz"
      sha256 "bb3ab37fe8e78bb5c9f4894e40cc93d0b3740aaa4c3db8b69f6c5041e2f4bcae"
    end
  end

  def install
    binary_name = Dir["*"].find { |f| f.start_with?("dldfs_") || f == "dldfs" }
    raise "Binary not found in the tarball!" unless binary_name
    chmod 0755, binary_name
    bin.install binary_name => "dldfs"
  end

  test do
    system "#{bin}/dldfs", "--version"
  end
end
