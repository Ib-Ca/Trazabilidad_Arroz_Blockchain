const fs = require('fs');
const path = require('path');
require('dotenv').config();

function loadCCP(org) {
  const p = process.env[`${org.toUpperCase()}_CCP`];
  return JSON.parse(fs.readFileSync(path.resolve(p), 'utf8'));
}

function orgConfig(org) {
  const U = org.toUpperCase();
  return {
    mspId: process.env[`${U}_MSP`],
    caURL: process.env[`${U}_CA_URL`],
    caName: process.env[`${U}_CA_NAME`],
    registrarId: process.env[`${U}_REGISTRAR_ID`],
    registrarSecret: process.env[`${U}_REGISTRAR_SECRET`],
    walletPath: process.env[`${U}_WALLET`],
    ccp: loadCCP(org),
  };
}

module.exports = {
  channelName: process.env.CHANNEL_NAME,
  chaincodeName: process.env.CC_NAME,
  orgConfig,
};
