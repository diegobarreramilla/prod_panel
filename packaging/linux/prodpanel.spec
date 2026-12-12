# Fedora and openSUSE. From a tarball made with `make dist`, which includes the
# Go modules so the build needs no network, as COPR builds:
#   rpmbuild -ba --define "_sourcedir build" packaging/linux/prodpanel.spec
Name:           prodpanel
# rpm.sh gives the version; COPR builds from the source package it makes.
Version:        %{?pp_version}%{!?pp_version:0.1.0}
Release:        1%{?dist}
Summary:        Productivity panel for developers on the desktop
License:        MIT
URL:            https://github.com/diegobarreramilla/prod_panel
Source0:        %{name}-%{version}.tar.gz

BuildRequires:  golang >= 1.24
BuildRequires:  cmake
BuildRequires:  gcc-c++
BuildRequires:  make
BuildRequires:  pkgconfig(xcb)
BuildRequires:  cmake(Qt6Quick)
BuildRequires:  cmake(Qt6Network)
BuildRequires:  cmake(LayerShellQt)
BuildRequires:  cmake(KF6WindowSystem)
# QML modules are loaded at run time, so no automatic dependency covers them.
Requires:       qt6-qtdeclarative
Requires:       qt6-qtwayland
Requires:       layer-shell-qt
Requires:       git
Recommends:     polkit

# Go binaries carry no build id.
%global debug_package %{nil}

%description
Shows coding time and GitHub activity on the wallpaper.

%prep
%autosetup

%build
export GOFLAGS=-mod=vendor GOTOOLCHAIN=local
# The binary is used where it is built: no search path for libraries.
make build %{?pp_version:VERSION=%{pp_version}} CMAKE_FLAGS=-DCMAKE_SKIP_RPATH=ON

%install
NO_LICENSE=1 NO_UFW=1 packaging/linux/stage.sh %{buildroot} %{_prefix}

%files
%license LICENSE
%{_bindir}/prodpanel
%{_bindir}/prodpanel-ui
%{_datadir}/applications/prodpanel.desktop
%{_datadir}/icons/hicolor/256x256/apps/prodpanel.png
%config(noreplace) %{_sysconfdir}/xdg/autostart/prodpanel.desktop
%{_prefix}/lib/firewalld/services/prodpanel.xml

%changelog
* Tue Dec 08 2026 ProdPanel <noreply@github.com> - 0.1.0-1
- First package
