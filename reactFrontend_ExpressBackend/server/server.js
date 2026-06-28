require('dotenv').config();

const express = require('express');
const path = require('path');
const { json } = express;

const app = express();

app.use(json());

// API routes
const apiRoutes = require('./routes');
app.use('/api', apiRoutes);

// Health check
app.get('/health', (req, res) => {
  res.status(200).json({ ok: true });
});

// Optional: serve static client (so / loads the website)
const clientDist = path.join(__dirname, '..', 'client');
app.use(express.static(clientDist));

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  // eslint-disable-next-line no-console
  console.log(`server listening on port ${PORT}`);
});

