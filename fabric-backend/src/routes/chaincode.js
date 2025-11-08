// src/routes/chaincode.js
const express = require('express');
const router = express.Router();
const { evaluate, submit } = require('../fabric/gateway');

// POST /api/evaluate  { org, userId, fcn, args }
router.post('/evaluate', async (req, res) => {
  try {
    const { org, userId, fcn, args = [] } = req.body;
    const result = await evaluate({ org, userId, fcn, args });
    res.json({ success: true, result: tryJson(result) });
  } catch (e) {
    res.status(500).json({ success: false, error: String(e) });
  }
});

// POST /api/submit  { org, userId, fcn, args, endorsingOrgs? }
router.post('/submit', async (req, res) => {
  try {
    const { org, userId, fcn, args = [], endorsingOrgs = [] } = req.body;
    const result = await submit({ org, userId, fcn, args, endorsingOrgs });
    res.json({ success: true, result: tryJson(result) });
  } catch (e) {
    res.status(500).json({ success: false, error: String(e) });
  }
});

function tryJson(s) {
  try { return JSON.parse(s); } catch { return s; }
}

module.exports = router;
