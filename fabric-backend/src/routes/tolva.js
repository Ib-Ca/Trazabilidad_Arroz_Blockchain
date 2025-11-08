const router = require('express').Router();
const { submit, evaluate } = require('../fabric/gateway');
const { requireUser } = require('../fabric/authz');

// Crear
router.post('/', requireUser('recepcion'), async (req, res) => {
  try {
    const { org, userId } = req;
    const bodyStr = JSON.stringify(req.body);
    const r = await submit({
      org, userId,
      fcn: 'RegistrarTolva',
      args: [bodyStr],
      // endorsingOrgs: ['Org1MSP','Org2MSP'], // si querés forzarlo
    });
    res.json({ ok: true, result: r || 'OK' });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

// Editar
router.put('/:id', requireUser('recepcion'), async (req, res) => {
  try {
    const { org, userId } = req;
    const body = { ...req.body, id: req.params.id };
    const r = await submit({ org, userId, fcn: 'EditarTolva', args: [JSON.stringify(body)] });
    res.json({ ok: true, result: r || 'OK' });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

// Borrar
router.delete('/:id', requireUser('recepcion'), async (req, res) => {
  try {
    const { org, userId } = req;
    const r = await submit({ org, userId, fcn: 'EliminarTolva', args: [req.params.id] });
    res.json({ ok: true, result: r || 'OK' });
  } catch (e) { res.status(500).json({ error: e.message }); }
});

// Consultar por ID
router.get('/:id', requireUser(null), async (req, res) => {
  try {
    const { org, userId } = req;
    const r = await evaluate({ org, userId, fcn: 'ConsultarTolva', args: [req.params.id] });
    res.json(JSON.parse(r));
  } catch (e) { res.status(500).json({ error: e.message }); }
});

// Listar / Buscar
router.post('/_search', requireUser(null), async (req, res) => {
  try {
    const { org, userId } = req;
    if (req.body && req.body.selector) {
      const r = await evaluate({ org, userId, fcn: 'BuscarTolvas', args: [JSON.stringify(req.body.selector)] });
      return res.json(JSON.parse(r || '[]'));
    }
    const r = await evaluate({ org, userId, fcn: 'ListarTolvas' });
    res.json(JSON.parse(r || '[]'));
  } catch (e) { res.status(500).json({ error: e.message }); }
});

module.exports = router;
