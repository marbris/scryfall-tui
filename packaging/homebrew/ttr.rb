# Tutor's Homebrew formula. Its published copy is Formula/ttr.rb in
# github.com/marbris/homebrew-tap (brew install marbris/tap/ttr);
# packaging/bump.sh in github.com/marbris/tutor sets the url and checksum.
class Ttr < Formula
  desc "Magic: The Gathering cards, rules and decks in the terminal"
  homepage "https://github.com/marbris/tutor"
  url "https://github.com/marbris/tutor/archive/refs/tags/v12.1.0.tar.gz"
  sha256 "1ddbf39964cdb901ca2c1996443227b9621025d6fb64735cf138408a0f6d02de"
  license "MIT"
  head "https://github.com/marbris/tutor.git", branch: "main"

  depends_on "go" => :build

  def install
    ldflags = %W[
      -X main.version=#{version}
      -X ttr/internal/packaged.By=homebrew
    ]
    system "go", "build", *std_go_args(ldflags:)
  end

  test do
    assert_match "ttr #{version} (from Homebrew)", shell_output("#{bin}/ttr version")
  end
end
