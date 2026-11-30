default :
	@echo "There is no default for your own safety."

git :
	@echo "Symlinking git dotfiles"
	ln -s $(HOME)/github/lmullen/dotfiles/git/gitconfig $(HOME)/.gitconfig 
	ln -s $(HOME)/github/lmullen/dotfiles/git/gitignore $(HOME)/.gitignore

R :
	@echo "Symlinking R dotfiles"
	ln -s $(HOME)/github/lmullen/dotfiles/R/Rprofile.R $(HOME)/.Rprofile 
	ln -s $(HOME)/github/lmullen/dotfiles/R/Renviron $(HOME)/.Renviron 
	mkdir -p $(HOME)/.R
	ln -s $(HOME)/github/lmullen/dotfiles/R/Makevars $(HOME)/.R/Makevars

latex :
	@echo "Symlinking LaTeX dotfiles"
	ln -s $(HOME)/github/lmullen/dotfiles/latex/texmf $(HOME)/texmf 

zsh :
	@echo "Symlinking ZSH dotfiles"
	ln -s $(HOME)/github/lmullen/dotfiles/zsh/zshrc.zsh $(HOME)/.zshrc 

fish :
	@echo "Symlinking fish dotfiles"
	ln -s $(HOME)/github/lmullen/dotfiles/fish/config.fish $(HOME)/.config/fish/config.fish
	ln -s $(HOME)/github/lmullen/dotfiles/fish/functions $(HOME)/.config/fish/functions
	ln -s $(HOME)/github/lmullen/dotfiles/fish/completions $(HOME)/.config/fish/completions
	mkdir -p $(HOME)/.config/fish/conf.d
	ln -s $(HOME)/github/lmullen/dotfiles/fish/conf.d/mise-activate.fish $(HOME)/.config/fish/conf.d/mise-activate.fish

neovim :
	@echo "Symlinking Neovim dotfiles"
	mkdir -p $(HOME)/.config/
	ln -s $(HOME)/github/lmullen/dotfiles/neovim $(HOME)/.config/nvim

ghostty :
	@echo "Symlinking Ghostty dotfiles"
	mkdir -p $(HOME)/.config/ghostty
	ln -s $(HOME)/github/lmullen/dotfiles/ghostty/config $(HOME)/.config/ghostty/config

schaff-apps :
	brew bundle install --file=$(HOME)/github/lmullen/dotfiles/homebrew/Schaff.Brewfile

gaustad-apps :
	brew bundle install --file=$(HOME)/github/lmullen/dotfiles/homebrew/Gaustad.Brewfile

launchd :
	@echo "Symlinking launchd plists"
	mkdir -p $(HOME)/Library/LaunchAgents
	ln -sf $(HOME)/github/lmullen/dotfiles/launchd/com.lmullen.backup-notes.plist $(HOME)/Library/LaunchAgents/com.lmullen.backup-notes.plist
	ln -sf $(HOME)/github/lmullen/dotfiles/launchd/com.lmullen.remove-old-downloads.plist $(HOME)/Library/LaunchAgents/com.lmullen.remove-old-downloads.plist
	ln -sf $(HOME)/github/lmullen/dotfiles/launchd/com.lmullen.backup-pkm.plist $(HOME)/Library/LaunchAgents/com.lmullen.backup-pkm.plist
	ln -sf $(HOME)/github/lmullen/dotfiles/launchd/com.lmullen.calendar-export.plist $(HOME)/Library/LaunchAgents/com.lmullen.calendar-export.plist

sandboxes :
	@echo "Creating Docker sandboxes"
	sbx env create $(HOME)/github/lmullen/dotfiles/sandboxes/env/dotfiles/sbxenv.yaml
	sbx env create --env-arg "LAW_CLAUDE=$(LAW_CLAUDE)" $(HOME)/github/lmullen/dotfiles/sandboxes/env/legal-modernism/sbxenv.yaml
	sbx env create $(HOME)/github/lmullen/dotfiles/sandboxes/env/lincolnmullen.com/sbxenv.yaml
	sbx env create $(HOME)/github/lmullen/dotfiles/sandboxes/env/relec/sbxenv.yaml

.PHONY : all default git R latex zsh neovim ghostty fish launchd schaff-apps gaustad-apps sandboxes

