const express = require('express');

const router = express.Router();

const { pingController } = require('../controllers/pingController');

// Example route
router.get('/ping', pingController);

module.exports = router;

