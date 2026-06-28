require('dotenv').config();

const express = require('express');
const { json } = express;

const app = express();

app.use(json());

// Routes
const apiRoutes = require('./routes');
app.use('/api', apiRoutes);

// Health check
app.get('/health', (req, res) => {
  res.status(200).json({ ok: true });
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  // eslint-disable-next-line no-console
  console.log(`node-api listening on port ${PORT}`);
});

