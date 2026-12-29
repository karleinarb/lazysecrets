# Bitwarden

lazysecrets reads Bitwarden through the
[Bitwarden CLI](https://bitwarden.com/help/cli/) (`bw`), which has to be
installed. It is off until the [config](config.md) turns it on, or lists
[accounts](#accounts-and-servers):

```yaml
providers:
  bitwarden:
    enabled: true
```

Folders are the sources, their items the vaults, and an item's fields
the secrets: `username`, `password` and `totp`, a card's or identity's
fields, custom fields and `notes`. `totp` is the current code: revealed,
it counts down to the next one and changes to it by itself (a Steam code
is asked from `bw`, and stays as it was read).
Items in an organization are listed in the folder you keep them in.

Press `L` to sign in. The first time it asks where, the US cloud, the EU
cloud or a self-hosted server (Bitwarden or Vaultwarden, by its URL), and
runs `bw login`. After that the vault is only locked: `L` runs `bw unlock`
and asks for your master password. The key it gets is kept in memory
only, so every start of lazysecrets asks again, unless `BW_SESSION` is set
in its environment.
Unlocking makes earlier keys invalid: a second lazysecrets window, or a
shell with `BW_SESSION`, has to unlock again.

To be asked once and not at every start, have the key remembered:

```yaml
providers:
  bitwarden:
    rememberSession: true
```

It is kept in the system's keyring, the Keychain on macOS and the Secret
Service (GNOME Keyring, KWallet) on Linux, one per account, and used
until `bw` stops taking it: after `bw lock`, `bw logout` or an unlock
somewhere else, `L` asks again. Your vault is then as safe as your login
session: any program running as you can ask the keyring for the key.
Without a keyring, signing in works as before and says the key isn't
remembered.

`bw` works on a local copy of the vault, which lazysecrets reads once and
keeps in memory, values too. `r` in the Sources pane syncs with the server
and reads it again.

Not there: attachments, the trash, and browsing by collection.

## Accounts and servers

`bw` holds one account. Accounts in the [config](config.md) add more:
each gets its own group in the Sources pane, `Bitwarden · home`, with its
own `L`.

```yaml
providers:
  bitwarden:
    accounts:
      - name: personal                       # bw's own account
        server: https://vault.bitwarden.eu   # the EU cloud
      - name: home
        dataDir: ~/.config/bw-home           # where bw keeps this account
        server: https://vault.example.com    # self-hosted: Bitwarden or Vaultwarden
```

- `dataDir` is a folder for bw's state (its `BITWARDENCLI_APPDATA_DIR`),
  one per account, made when you sign in. One account can leave it out:
  that's the one plain `bw` uses.
- `server` is where `L` signs the account in, instead of asking. bw only
  changes server while signed out: to move an account, `bw logout` first,
  with its `dataDir` in `BITWARDENCLI_APPDATA_DIR` if it has one.

## Links

```
lazysecrets://bitwarden/work/github/password
```

A link names the folder, the item and the field, not the account: it
opens in whichever account has them. Items sharing a name in a folder are
told apart by username, `github (alice)`, or by ID when that doesn't.

[`lazysecrets get`](integration.md) and `list` can't ask for a password:
they read the vault a remembered key or `BW_SESSION` unlocks.

```sh
export BW_SESSION=$(bw unlock --raw)
lazysecrets get lazysecrets://bitwarden/work/github/password
```
