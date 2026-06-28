(() => {
  // Footer year
  const yearEl = document.querySelector('[data-year]');
  if (yearEl) yearEl.textContent = String(new Date().getFullYear());

  // Mobile nav toggle
  const header = document.querySelector('[data-header]');
  const toggleBtn = document.querySelector('[data-nav-toggle]');
  const navMenu = document.querySelector('[data-nav-menu]');

  if (toggleBtn && navMenu) {
    toggleBtn.addEventListener('click', () => {
      const isOpen = navMenu.getAttribute('data-open') === 'true';
      navMenu.setAttribute('data-open', String(!isOpen));
      toggleBtn.setAttribute('aria-expanded', String(!isOpen));
    });

    // Close on link click (mobile)
    navMenu.querySelectorAll('a').forEach(a => {
      a.addEventListener('click', () => {
        navMenu.setAttribute('data-open', 'false');
        toggleBtn.setAttribute('aria-expanded', 'false');
      });
    });
  }

  // Contact form submit (tries backend, falls back to mailto)
  const form = document.getElementById('contact-form');
  const note = document.getElementById('contact-form-note');
  if (form) {
    form.addEventListener('submit', async (e) => {
      e.preventDefault();

      if (note) note.textContent = 'Sending request...';

      const data = new FormData(form);
      const payload = Object.fromEntries(data.entries());

      try {
        // If backend is running on same host and serves /api/contact
        const res = await fetch('/api/contact', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });

        if (!res.ok) throw new Error('API request failed');

        if (note) note.textContent = 'Request sent. We will contact you shortly.';
        form.reset();
      } catch (err) {
        // Fallback: mailto
        const name = payload.name || '';
        const email = payload.email || '';
        const company = payload.company || '';
        const topic = payload.topic || '';
        const message = payload.message || '';

        const subject = encodeURIComponent(`Consultation request - ${topic}`);
        const body = encodeURIComponent(
          `Name: ${name}\nEmail: ${email}\nCompany: ${company}\nTopic: ${topic}\n\nMessage:\n${message}`
        );

        if (note) note.textContent = 'Could not reach API. Opening your email client...';
        window.location.href = `mailto:hello@nexacore.example?subject=${subject}&body=${body}`;
      }
    });
  }
})();

