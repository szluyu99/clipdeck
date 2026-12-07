cask "clipdeck" do
  version "0.13.0"
  sha256 "c24489cd6453aba2554c588de159148fb774599ac25ef181d0c3f8c0acaca92e"

  url "https://github.com/szluyu99/clipdeck/releases/download/v#{version}/clipdeck-#{version}.dmg"
  name "ClipDeck"
  desc "Clipboard history and snippets"
  homepage "https://github.com/szluyu99/clipdeck"

  livecheck do
    url :url
    strategy :github_latest
  end

  # The app updates itself, from the same releases.
  auto_updates true
  depends_on macos: :monterey

  app "ClipDeck.app"

  # The app is signed with a certificate of its own rather than a Developer
  # ID, and is not notarized: quarantined, as Homebrew leaves what it
  # downloads, macOS refuses to open it until it is allowed in the Privacy &
  # Security settings. It comes from the releases this cask names, checked by
  # its sha256, so it is opened as installed. (A block rather than the
  # declarative steps Homebrew now asks of its own casks, which have none that
  # can do this.)
  postflight do
    system_command "/usr/bin/xattr",
                   args: ["-dr", "com.apple.quarantine", "#{appdir}/ClipDeck.app"]
  end

  zap trash: [
    "~/Library/Application Support/ClipDeck",
    "~/Library/Caches/dev.luzhenyu.clipdeck",
    "~/Library/Preferences/dev.luzhenyu.clipdeck.plist",
  ]
end
