import os

from flask import Flask, render_template


def create_app():
    app = Flask(__name__, template_folder="templates", static_folder="static")

    @app.get("/")
    def index():
        # Example of reading an env var (optional)
        sample_env = os.getenv("SAMPLE_ENV", "not-set")
        return render_template("index.html", sample_env=sample_env)

    return app


app = create_app()

if __name__ == "__main__":
    # Development server
    app.run(host="0.0.0.0", port=int(os.getenv("PORT", "5000")), debug=True)

