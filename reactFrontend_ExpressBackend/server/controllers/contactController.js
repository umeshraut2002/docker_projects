const contactController = (req, res) => {
  const { name, email, company, topic, message } = req.body || {};

  // Basic validation
  if (!name || !email || !topic || !message) {
    return res.status(400).json({
      error: 'Missing required fields',
      required: ['name', 'email', 'topic', 'message']
    });
  }

  // In a real app you'd persist to DB / send email.
  return res.status(200).json({
    ok: true,
    received: { name, email, company, topic, message }
  });
};

module.exports = { contactController };

