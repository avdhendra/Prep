import os
import pytest
from fastapi.testclient import TestClient
from main import app

client = TestClient(app)

@pytest.mark.parametrize("model,text,expected", [
    ("vader", "I love this!", "positive"),
    ("vader", "I hate this!", "negative"),
    ("vader", "This is ok.", "neutral"),
    ("textblob", "I love this!", "positive"),
    ("textblob", "I hate this!", "negative"),
    ("textblob", "This is ok.", "neutral"),
])
def test_sentiment_models(monkeypatch, model, text, expected):
    monkeypatch.setenv("SENTIMENT_MODEL", model)
    response = client.post("/analyze", json={"text": text})
    assert response.status_code == 200
    assert response.json()["sentiment"] == expected

def test_root():
    response = client.get("/")
    assert response.status_code == 200
    assert response.json()["status"] == "ok" 