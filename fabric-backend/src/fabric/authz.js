const { registerOrEnrollUser } = require('./gateway');

function pickOrg(req) {
  const h = (req.headers['x-org'] || '').toLowerCase();
  if (h === 'org2') return 'org2';
  return 'org1';
}

function requireUser(roleNeeded) {
  return async (req, res, next) => {
    try {
      const org = pickOrg(req);
      const userId = req.headers['x-user'] || 'test-user';
      const role = req.headers['x-role'] || roleNeeded; // opcional: rol declarado

      // Enroll on demand con el rol declarado (si no existe)
      await registerOrEnrollUser({ org, userId, role });

      // Guardar en req
      req.org = org;
      req.userId = userId;
      req.userRole = role;

      // Aquí podrías validar roles a nivel backend:
      if (roleNeeded && role !== roleNeeded && role !== 'admin') {
        return res.status(403).json({ error: 'Permisos insuficientes' });
      }

      next();
    } catch (e) {
      console.error(e);
      res.status(500).json({ error: e.message });
    }
  };
}

module.exports = { requireUser, pickOrg };
