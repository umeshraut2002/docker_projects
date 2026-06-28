const express = require('express');

const router = express.Router();

const { requestLogger } = require('../middleware/requestLogger');
const { pingController } = require('../controllers/pingController');

router.use(requestLogger);
router.get('/ping', pingController);

module.exports = router;

