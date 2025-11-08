const express = require('express');
const cors = require('cors');
require('dotenv').config();

//route
const enrollRoutes = require('./routes/enroll');
const chaincodeRoutes = require('./routes/chaincode');
const tolvaRoutes = require('./routes/tolva');

const app = express();

//middleware
app.use(cors());
app.use(express.json());


app.get('/health', (_, res) => res.json({ ok: true }));

//api
app.use('/api', enrollRoutes);
app.use('/api', chaincodeRoutes);
app.use('/tolva', tolvaRoutes);


const PORT = process.env.PORT || 3000;
app.listen(PORT, () => console.log(`API listening on :${PORT}`));
