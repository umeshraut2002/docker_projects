const express = require('express');

const router = express.Router();

const { requestLogger } = require('../middleware/requestLogger');
const { pingController } = require('../controllers/pingController');
const { contactController } = require('../controllers/contactController');

router.use(requestLogger);

router.get('/ping', pingController);

router.post('/contact', contactController);

module.exports = router;

