class Dldfs < Formula
  desc "Blazing-fast multi-connection downloader"
  homepage "https://github.com/Mark-0731/dldfs-cli"
  version "1.0.0"

  if OS.mac? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_amd64.tar.gz"
    sha256 "160b92352a1e76e10e0506ae3edf307da96e39f84557a44a07bb0aecfa1d2056"
  elsif OS.mac? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_darwin_arm64.tar.gz"
    sha256 "e571f4c9c2a0675599a1624547e856f504ec1f61e17205932dd87699aff5af28"
  elsif OS.linux? && Hardware::CPU.intel?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_amd64.tar.gz"
    sha256 "f4305bbe942ebe874e67164eb7e92cf8ae00a655db0ffdb5988f584d54115935"
  elsif OS.linux? && Hardware::CPU.arm?
    url "https://github.com/Mark-0731/homebrew-dldfs/raw/main/release/dldfs_linux_arm64.tar.gz"
    sha256 "bb3ab37fe8e78bb5c9f4894e40cc93d0b3740aaa4c3db8b69f6c5041e2f4bcae"
  end

  def install
  # Detect the OS/CPU binary
  binary_name = if OS.mac? && Hardware::CPU.intel?
                  "dldfs_darwin_amd64"
                elsif OS.mac? && Hardware::CPU.arm?
                  "dldfs_darwin_arm64"
                elsif OS.linux? && Hardware::CPU.intel?
                  "dldfs_linux_amd64"
                elsif OS.linux? && Hardware::CPU.arm?
                  "dldfs_linux_arm64"
                end

  # Install and rename to `dldfs`
  bin.install "release/#{binary_name}" => "dldfs"
end
end