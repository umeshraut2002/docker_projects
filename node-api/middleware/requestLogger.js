// Simple middleware example
const requestLogger = (req, res, next) => {
  // eslint-disable-next-line no-console
  console.log(`${req.method} ${req.originalUrl}`);
  next();
};

module.exports = { requestLogger };

