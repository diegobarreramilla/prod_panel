#!/bin/sh
# Builds build/x86_64/prodpanel-<version>-1.<dist>.x86_64.rpm, e.g. in a container:
#   docker run --rm -v $PWD:/src -w /src fedora:43 packaging/linux/rpm.sh
set -eu
dnf -y -q install rpm-build 'dnf-command(builddep)' golang git make tar >/dev/null
dnf -y -q builddep packaging/linux/prodpanel.spec >/dev/null
git config --global --add safe.directory "$PWD" # owned by another user in a container
# Given (a release), it also goes into the program; else it says "dev".
make dist VERSION="${VERSION:-0.1.0}"
rpmbuild -ba ${VERSION:+--define "pp_version $VERSION"} --define "_topdir $(mktemp -d)" --define "_sourcedir $PWD/build" --define "_rpmdir $PWD/build" packaging/linux/prodpanel.spec >/dev/null 2>build/rpm.log || { tail -30 build/rpm.log; exit 1; }
ls build/x86_64/*.rpm
