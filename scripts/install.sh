#!/usr/bin/env bash
# odachi installer · un solo binario, sin daemon, sin telemetría.
#
# Baja el binario de una release, verifica su sha256 y recién ahí lo instala.
# Si el checksum no coincide, no se instala nada: un instalador que deja un
# binario a medio verificar es peor que no tener instalador.
#
# Variables de entorno (las tres son opcionales):
#   ODACHI_VERSION   versión a instalar (default: la última release publicada)
#   ODACHI_BASE_URL  base de descarga (default: la URL de releases de GitHub).
#                    También acepta file://, que es lo que permite probar este
#                    script sin red.
#   ODACHI_BIN_DIR   carpeta de destino (default: $HOME/.local/bin)
set -euo pipefail

REPO="biggs-100/odachi"

die() {
	printf 'odachi: %s\n' "$1" >&2
	exit 1
}

# 0 · herramientas: sin curl no hay descarga, sin tar no hay binario, y sin un
# verificador de sha256 no se instala nada (nunca "seguir sin verificar").
for tool in curl tar; do
	command -v "$tool" >/dev/null 2>&1 || die "me falta $tool para bajar y descomprimir la release; instalalo y volvé a correr esto"
done

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d' ' -f1
	else
		return 1
	fi
}

if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
	die "no tengo sha256sum ni shasum para verificar la descarga, y no voy a instalar algo sin verificar"
fi

# 1 · plataforma. Lo que no está acá se dice, no se adivina.
#
# ODACHI_OS y ODACHI_ARCH existen para dos casos concretos: un entorno que
# reporta mal su plataforma, y los tests, que necesitan ejercitar la misma
# detección sin depender de un uname(1) falso ganándole al real en el PATH. Los
# dos se validan contra la misma lista: un valor inventado no instala nada.
os=${ODACHI_OS:-}
if [ -z "$os" ]; then
	case "$(uname -s 2>/dev/null || echo desconocido)" in
		Linux) os=linux ;;
		Darwin) os=darwin ;;
		*)
			die "no sé instalar en $(uname -s 2>/dev/null || echo esta plataforma); este instalador cubre linux y darwin (en Windows el equivalente es scripts/install.ps1)"
			;;
	esac
fi
case "$os" in
	linux | darwin) ;;
	*) die "no sé instalar en $os; este instalador cubre linux y darwin (en Windows el equivalente es scripts/install.ps1)" ;;
esac

arch=${ODACHI_ARCH:-}
if [ -z "$arch" ]; then
	case "$(uname -m 2>/dev/null || echo desconocido)" in
		x86_64 | amd64) arch=amd64 ;;
		aarch64 | arm64) arch=arm64 ;;
		*)
			die "no sé instalar en la arquitectura $(uname -m 2>/dev/null || echo desconocida); las releases cubren amd64 y arm64"
			;;
	esac
fi
case "$arch" in
	amd64 | arm64) ;;
	*) die "no sé instalar en la arquitectura $arch; las releases cubren amd64 y arm64" ;;
esac

# 2 · versión: la que pidió el humano, o la última release.
version=${ODACHI_VERSION:-}
if [ -z "$version" ]; then
	# La respuesta se guarda primero y se parsea después: así el pipeline no le
	# corta la descarga a curl cuando el parseo ya encontró lo que buscaba.
	latest=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest") ||
		die "no pude consultar la última release en GitHub; pasá ODACHI_VERSION=<versión> y volvé a correr esto"
	version=$(printf '%s\n' "$latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')
	[ -n "$version" ] || die "no pude averiguar la última versión en GitHub; pasá ODACHI_VERSION=<versión> y volvé a correr esto"
fi
# El tag lleva "v" (v1.2.3); el archivo se llama odachi_1.2.3_...
version=${version#v}
[ -n "$version" ] || die "la versión llegó vacía; pasá ODACHI_VERSION=<versión>"

asset="odachi_${version}_${os}_${arch}.tar.gz"

# 3 · base de descarga configurable: es la costura que permite probar esto sin red.
base=${ODACHI_BASE_URL:-https://github.com/$REPO/releases/download/v$version}
base=${base%/}

tmp=$(mktemp -d "${TMPDIR:-/tmp}/odachi-install.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT

# 4 · descarga y verificación, en un directorio temporal: el destino no se toca
# hasta que el archivo demuestra ser el que la release publicó.
curl -fsSL -o "$tmp/$asset" "$base/$asset" || die "no pude descargar $base/$asset; revisá la versión y tu conexión"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || die "no pude descargar $base/checksums.txt; sin checksums no instalo nada"
curl -fsSL -o "$tmp/checksums.txt.sigstore.json" "$base/checksums.txt.sigstore.json" || die "no pude descargar $base/checksums.txt.sigstore.json; sin la firma, el checksum y el binario vendrían del mismo lugar y eso no prueba nada"

# La firma es lo que hace confiable al checksum: los dos bajan del mismo host, y
# sin verificarla la cadena termina en GitHub, no en la release. Se exige cosign:
# un chequeo que corre sólo a veces es una degradación silenciosa.
if [ -n "${ODACHI_COSIGN:-}" ]; then
	cosign_bin=$ODACHI_COSIGN
else
	command -v cosign >/dev/null 2>&1 ||
		die "me falta cosign para verificar la firma de checksums.txt; instalalo desde https://docs.sigstore.dev/cosign/system_config/installation/ y volvé a correr esto"
	cosign_bin=cosign
fi
"$cosign_bin" verify-blob \
	--bundle "$tmp/checksums.txt.sigstore.json" \
	--certificate-identity "https://github.com/$REPO/.github/workflows/release.yml@refs/tags/v$version" \
	--certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
	"$tmp/checksums.txt" >/dev/null 2>&1 ||
	die "la firma de checksums.txt no verifica contra este workflow y esta versión: el archivo no es el que la release publicó, y no instalé nada"

expected=$(awk -v name="$asset" '($2 == name || $2 == "*" name) { print $1; exit }' "$tmp/checksums.txt")
[ -n "$expected" ] || die "checksums.txt no trae el hash de $asset; no instalo algo que la release no certifica"

actual=$(sha256_of "$tmp/$asset") || die "no pude calcular el sha256 de $asset"
if [ "$expected" != "$actual" ]; then
	die "el checksum de $asset no coincide (esperaba $expected, obtuve $actual): el archivo está corrupto o no es el que dice ser, y no instalé nada"
fi

mkdir -p "$tmp/out"
tar -xzf "$tmp/$asset" -C "$tmp/out" || die "no pude descomprimir $asset"
[ -f "$tmp/out/odachi" ] || die "$asset no trae el binario odachi"

# 5 · instalación: $ODACHI_BIN_DIR, o $HOME/.local/bin, o al lado de donde se
# corrió el script si no hay permiso de escritura.
if [ -z "${ODACHI_BIN_DIR:-}" ] && [ -z "${HOME:-}" ]; then
	die "no sé dónde instalar: no hay HOME en este entorno; pasá ODACHI_BIN_DIR=<carpeta>"
fi
bin_dir=${ODACHI_BIN_DIR:-$HOME/.local/bin}

# Copy next to the destination and move it into place: an interrupted copy must
# never leave a truncated binary where a working one used to be. Same rule the
# tool applies to every file it writes.
install_into() {
	target_dir=$1
	mkdir -p "$target_dir" 2>/dev/null || return 1
	staged="$target_dir/.odachi.$$"
	cp "$tmp/out/odachi" "$staged" 2>/dev/null || { rm -f "$staged"; return 1; }
	chmod +x "$staged" 2>/dev/null || { rm -f "$staged"; return 1; }
	mv -f "$staged" "$target_dir/odachi" 2>/dev/null || { rm -f "$staged"; return 1; }
	dest="$target_dir/odachi"
	return 0
}

if ! install_into "$bin_dir"; then
	dest="./odachi"
	cp "$tmp/out/odachi" "$dest" || die "no pude escribir en $bin_dir ni en la carpeta actual"
	printf 'odachi: no pude escribir en %s, así que lo dejé en %s\n' "$bin_dir" "$dest" >&2
fi
chmod +x "$dest"

# 6 · qué quedó instalado, y cómo usarlo desde cualquier carpeta.
printf 'odachi %s instalado en %s\n' "$version" "$dest"

# WSL da Linux para el binario, pero no para el entorno: este odachi y el que
# corre `odachi setup` viven en el home de la distro, no en el de Windows. Un
# agente que corre en Windows lee C:\Users\<usuario> y no encuentra ninguno de
# los dos. Se detecta con las variables que exporta WSL.
wsl=no
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ]; then
	wsl=yes
	printf 'odachi: WSL detectado (%s): este binario y `odachi setup` viven en el home de Linux (%s), no en el de Windows.\n' "${WSL_DISTRO_NAME:-WSL}" "${HOME:-$bin_dir}" >&2
	printf 'odachi: si tu agente corre en Windows, instala odachi en Windows y corre `odachi setup` allí también.\n' >&2
fi

if [ "$dest" = "$bin_dir/odachi" ]; then
	case ":${PATH:-}:" in
		*":$bin_dir:"*) ;;
		*)
			if [ "$wsl" = yes ]; then
				printf 'odachi: %s no está en tu PATH; en WSL agrega esto a ~/.profile (shells de login) o a ~/.bashrc (shells interactivos) y abre una terminal nueva:\n  export PATH="%s:$PATH"\n' "$bin_dir" "$bin_dir" >&2
			else
				printf 'odachi: %s no está en tu PATH; pegá esto en tu ~/.bashrc (o ~/.zshrc) y abrí una terminal nueva:\n  export PATH="%s:$PATH"\n' "$bin_dir" "$bin_dir" >&2
			fi
			;;
	esac
fi

# 7 · la primera conversación tiene que encontrar un agente que sepa odachi.
if [ -n "${ODACHI_NO_SETUP:-}" ]; then
	printf 'odachi: ODACHI_NO_SETUP=1; instalé solo el binario.\n'
else
	"$dest" setup || printf 'odachi: el binario quedó instalado, pero el setup global no terminó; corré odachi setup otra vez.\n' >&2
fi
