# Homebrew's mise installs a fish/vendor_conf.d/mise-activate.fish that turns
# mise on in every fish session. fish runs only the first conf.d file of a
# given name and reads ~/.config/fish/conf.d before the vendor directories, so
# this empty file, symlinked there, keeps that one from running. config.fish
# turns mise on only in projects that have a mise config.
