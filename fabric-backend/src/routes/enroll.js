const express = require('express');
const router = express.Router();
const { registerOrEnrollUser } = require('../fabric/gateway');

router.post('/enroll', async (req, res) => {
  const { org, userId, role, perms } = req.body;
  try {
    await registerOrEnrollUser({ org, userId, role, perms });
    res.json({ success: true, message: `Usuario ${userId} enrolado en ${org}` });
  } catch (err) {
    res.status(500).json({ success: false, error: err.message });
  }
});

module.exports = router;
