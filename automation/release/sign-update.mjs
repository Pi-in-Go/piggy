import { createPrivateKey, createPublicKey, sign, verify } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';

const pem = process.env.PIGGY_UPDATE_SIGNING_KEY;
if (!pem) {
  console.log('PIGGY_UPDATE_SIGNING_KEY unset; skipping update signature.');
} else {
  const key = createPrivateKey(pem);
  if (key.asymmetricKeyType !== 'ed25519') throw new Error('Expected an Ed25519 signing key');
  const path = 'release/update.json';
  const data = readFileSync(path);
  const signature = sign(null, data, key);
  if (!verify(null, data, createPublicKey(key), signature)) throw new Error('Update signature failed');
  writeFileSync(path + '.sig', signature.toString('base64') + '\n', { flag: 'wx' });
}
