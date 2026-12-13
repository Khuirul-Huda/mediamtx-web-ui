# Encrypted secrets

Some things mtx-ui stores are secrets: camera addresses often contain a password, and the server keeps the keys
that make sign-in work. mtx-ui encrypts these in its database. Someone who copies only the database file cannot read
them.

## What is encrypted

| Encrypted | Not encrypted |
|---|---|
| camera and source addresses of channels | channel names and paths |
| the server's sign-in keys | user names and roles |
| | the audit log |

Your own password is not on this list because mtx-ui never has it. See [Security](./security).

Each value is encrypted with AES-256-GCM and tied to the row it belongs to. A value copied into another row does not
open.

## Where the key lives

The key is 32 random bytes written in base64. mtx-ui looks for it in this order:

1. the file named by `--secret-key-file` or `MTXUI_SECRET_KEY_FILE`;
2. the key itself in `MTXUI_SECRET_KEY`;
3. `secret.key` in the data folder, which mtx-ui creates on first run.

Option 3 needs no setup, but the key then sits next to the database. Anyone who copies the whole data folder has
both. A key kept somewhere else, such as a mounted secret or a file outside the backups, is stronger.

To make a key file yourself:

```sh
head -c 32 /dev/urandom | base64 > /etc/mtx-ui/secret.key
chmod 600 /etc/mtx-ui/secret.key
mtx-ui --secret-key-file /etc/mtx-ui/secret.key
```

mtx-ui refuses a key file that other users on the computer can read.

## If the key is wrong or lost

If the key does not open the database, mtx-ui stops at startup with
`the secret key does not match this database` and changes nothing. Start it again with the right key.

**Keep a copy of the key with your backups, but not in the same place.** Without the key, the encrypted values
cannot be recovered. You would have to delete the data folder and set up mtx-ui again.

## Changing the key

1. Stop mtx-ui. The change is refused while mtx-ui is running on the same data folder.
2. Make a new key file, as shown above.
3. Run:

   ```sh
   mtx-ui secrets rotate --data ./mtx-ui-data --new-key-file /etc/mtx-ui/new.key
   ```

   Add `--secret-key-file` if the current key is not `secret.key` in the data folder. Everything is re-encrypted in
   one step. If anything fails, nothing is changed.
4. Point `--secret-key-file` at the new file, or replace `secret.key` in the data folder with it.
5. Start mtx-ui.

The old key stops working after step 3.
