const requestLogger = (req, res, next) => {
  const now = new Date().toISOString();
  // eslint-disable-next-line no-console
  console.log(`[${now}] ${req.method} ${req.originalUrl}`);
  next();
};

module.exports = { requestLogger };

