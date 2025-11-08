// src/fabric/gateway.js
const { Wallets, Gateway } = require('fabric-network');
const FabricCAServices = require('fabric-ca-client');
const path = require('path');
const fs = require('fs');
const { orgConfig, channelName, chaincodeName } = require('./config');

/** Ensure wallet folder exists and return FileSystem wallet */
async function getWallet(walletPath) {
  const abs = path.resolve(walletPath);
  if (!fs.existsSync(abs)) fs.mkdirSync(abs, { recursive: true });
  return Wallets.newFileSystemWallet(abs);
}

/** Enroll admin (registrar) if missing in wallet */
async function ensureAdminEnrolled(cfg, wallet) {
  const adminId = await wallet.get(cfg.registrarId);
  if (adminId) return adminId;

  const ca = new FabricCAServices(cfg.caURL, { verify: false }, cfg.caName);
  const enrollment = await ca.enroll({
    enrollmentID: cfg.registrarId,
    enrollmentSecret: cfg.registrarSecret,
  });

  const identity = {
    credentials: {
      certificate: enrollment.certificate,
      privateKey: enrollment.key.toBytes(),
    },
    mspId: cfg.mspId,
    type: 'X.509',
  };
  await wallet.put(cfg.registrarId, identity);
  return identity;
}

/**
 * Registra y enrola un usuario de la org con atributos ABAC.
 * role: string (p.ej. 'admin','recepcion','operador_secado', etc.)
 * perms: array<string> opcional (p.ej. ['tolva:rw','secado:r'])
 */
async function registerOrEnrollUser({ org, userId, role, perms = [] }) {
  const cfg = orgConfig(org);
  const wallet = await getWallet(cfg.walletPath);

  // Si ya existe la credencial, no hacemos nada
  if (await wallet.get(userId)) return;

  // Asegurar admin (registrar) enrolado
  await ensureAdminEnrolled(cfg, wallet);

  // Reconstruir contexto del admin para operar con el CA
  const adminIdentity = await wallet.get(cfg.registrarId);
  const provider = wallet.getProviderRegistry().getProvider(adminIdentity.type);
  const adminUser = await provider.getUserContext(adminIdentity, cfg.registrarId);

  const ca = new FabricCAServices(cfg.caURL, { verify: false }, cfg.caName);

  // Registrar usuario con atributos (ABAC): se graban en el ecert
  const secret = await ca.register(
    {
      enrollmentID: userId,
      role: 'client',
      // affiliation: 'org1.department1', // si usás affiliations en tu CA
      attrs: [
        { name: 'role', value: String(role || ''), ecert: true },
        { name: 'perms', value: JSON.stringify(perms || []), ecert: true },
      ],
    },
    adminUser
  );

  // Enroll del usuario
  const enrollment = await ca.enroll({ enrollmentID: userId, enrollmentSecret: secret });
  const identity = {
    credentials: {
      certificate: enrollment.certificate,
      privateKey: enrollment.key.toBytes(),
    },
    mspId: cfg.mspId,
    type: 'X.509',
  };
  await wallet.put(userId, identity);
}

/** Crea y retorna un Gateway conectado para una identidad */
async function getGateway({ org, userId }) {
  const cfg = orgConfig(org);
  const wallet = await getWallet(cfg.walletPath);

  const gateway = new Gateway();
  await gateway.connect(cfg.ccp, {
    wallet,
    identity: userId,
    discovery: { enabled: true, asLocalhost: true }, // test-network local
  });
  return gateway;
}

/** Evaluación (lecturas) */
async function evaluate({ org, userId, fcn, args = [] }) {
  const gateway = await getGateway({ org, userId });
  try {
    const network = await gateway.getNetwork(channelName);
    const contract = network.getContract(chaincodeName);
    const res = await contract.evaluateTransaction(fcn, ...args);
    return res.toString();
  } finally {
    gateway.disconnect();
  }
}

/** Envío (escrituras). Opcionalmente fijar endorsing orgs */
async function submit({ org, userId, fcn, args = [], endorsingOrgs = [] }) {
  const gateway = await getGateway({ org, userId });
  try {
    const network = await gateway.getNetwork(channelName);
    const contract = network.getContract(chaincodeName);

    const tx = contract.createTransaction(fcn);
    if (endorsingOrgs.length) {
      // e.g. ['Org1MSP','Org2MSP'] para exigir ambas
      tx.setEndorsingOrganizations(...endorsingOrgs);
    }

    const res = await tx.submit(...args);
    return res.toString();
  } finally {
    gateway.disconnect();
  }
}

module.exports = {
  registerOrEnrollUser,
  evaluate,
  submit,
};
