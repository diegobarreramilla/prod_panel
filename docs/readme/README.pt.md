# ProdPanel

[Español](../../README.md) · [English](README.en.md) · **Português** · [中文](README.zh.md) · [हिन्दी](README.hi.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md)

Sua atividade como desenvolvedor, no papel de parede. Um painel discreto para
Linux e Windows com suas horas de trabalho, commits, pull requests e repositórios recentes.

<p>
  <img src="../img/dark.png" width="760" alt="Painel de blocos com tema escuro e dados de exemplo">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="Janela de ajustes com pré-visualização">
</p>

- **Leve:** cerca de 45 MB somando os dois processos e CPU quase nula em repouso.
- **Em dia:** o que é local aparece na hora; o GitHub, a cada 2 minutos.
- **Privado:** as horas ficam no seu computador e o token, no chaveiro do sistema.
- **Seu:** formato, temas, cores, tamanho e seções, com pré-visualização instantânea.
- **No seu idioma:** espanhol, inglês, português, chinês, hindi, francês, alemão, russo, japonês e coreano.

## Instalação

| Sistema | Pacote |
|---|---|
| Debian 13, Ubuntu 26.04 e derivadas | `.deb` |
| Fedora | `.rpm` |
| Qualquer outro Linux | AppImage: dê permissão de execução e abra |
| Windows 10 e 11 | `ProdPanel-Setup.exe` |
| Arch e derivadas | A partir do código, abaixo |

Até haver versões publicadas, os pacotes são baixados na aba Actions do GitHub,
em “Artifacts”, ou gerados com `make deb`, `make rpm` ou `make appimage`
(precisam de Docker). Com os pacotes, o painel abre sozinho ao iniciar a sessão;
isso se desativa em Ajustes → Sistema.

### A partir do código (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # conecta o GitHub
```

Para atualizar: `make install && systemctl --user restart prodpanel prodpanel-ui`.

Para ver antes com dados inventados: `make demo`. Para remover: `make uninstall`.

### Conectar o GitHub

Clique no aviso do painel ou execute `prodpanel login`: ele mostra um código, você
o digita em github.com/login/device e pronto, sem criar tokens. Por padrão só pede
`read:user`, a atividade pública. Para repositórios privados (Ajustes →
Monitoramento, ou `prodpanel login --private`) o GitHub só oferece `repo`, que
**também permite escrever**; o ProdPanel nunca escreve. Se você usa o `gh` e já
entrou, não precisa de nada; `prodpanel login --token` aceita um token feito à mão.

### Como ler

Cada bloco conta uma única coisa, e os detalhes aparecem ao apontar:

- **Tempo:** o anel é sua meta diária.
- **Números:** até quatro, à sua escolha.
- **Contribuições:** seu calendário do GitHub.
- **Pendências:** o que precisa de você, por urgência: seus PRs com a CI quebrada,
  reviews que esperam por você, trabalho não enviado e o resto dos seus PRs.
- **Repositórios:** os mais recentes.
- **Tarefas:** seus pendentes, por prioridade e prazo. O círculo risca uma,
  um clique duplo a edita, a roda mostra o resto e o título filtra hoje, semana ou mês.
  Também pelo terminal: `prodpanel task add "Ligar para o banco" -p high -d tomorrow`.

Quase tudo abre no navegador com um clique.

### Ajustes

Clique com o botão direito no painel, use o ícone que aparece ao apontar para ele
ou procure “ProdPanel” no menu de aplicativos.

## Ambientes de trabalho

| | Estado |
|---|---|
| KDE Plasma 6 (Wayland) | Testado |
| Hyprland, Sway, Niri, X11 | Deve funcionar; não testado |
| GNOME (Wayland) | Janela normal: não permite fixá-la no fundo |
| macOS, Windows | Planejado: [o que falta](../DISTRIBUCION.md#windows-y-macos) |

## Como as horas são medidas

É uma estimativa. Conta salvar arquivos nos seus repositórios, usar o git e a
atividade no VS Code. Sinais separados por menos de 10 minutos formam um mesmo
período; uma pausa maior não soma, e trabalhar em dois projetos ao mesmo tempo não
conta em dobro. Ler código sem mexer em nada pode não ser registrado, e programas
que escrevem nos seus repositórios podem somar.

## Mais

O resto da documentação está em espanhol.

[Configuração](../CONFIGURACION.md) · [Arquitetura](../ARQUITECTURA.md) · [Adicionar idiomas e blocos](../EXTENDER.md) · [Plano e etapas](../PLAN.md) · [Distribuição](../DISTRIBUCION.md) · [Plano de instalação](../PLAN_INSTALACION.md) · [Integrações](../INTEGRACIONES.md) · [Branches e PRs](../CONTRIBUIR.md) · Licença MIT
