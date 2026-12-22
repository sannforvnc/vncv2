#!/usr/bin/env bash
# Keep the descriptor open until the installer exits. Never remove a lock file:
# another process could still be using its inode.
acquire_install_lock(){
 local path=$1 timeout=$2
 if ! exec 9>"$path"; then
  echo 'Tidak dapat membuka kunci installer. Periksa izin direktori /run.' >&2
  return 1
 fi
 if ! flock -w "$timeout" 9; then
  echo 'Installer lain masih berjalan atau memegang kunci. Tunggu hingga selesai, lalu coba lagi.' >&2
  echo 'Periksa proses dengan: sudo fuser -v /run/zetacloud.install.lock' >&2
  return 1
 fi
}
