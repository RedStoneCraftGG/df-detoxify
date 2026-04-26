from fastapi import FastAPI
from pydantic import BaseModel
from detoxify import Detoxify

app = FastAPI()

model = None

class TextInput(BaseModel):
    text: str

@app.on_event("startup")
def load_model():
    global model

    # original, unbiased, multilingual
    model = Detoxify("original")

@app.post("/predict")
def predict(input: TextInput):
    result = model.predict(input.text)
    cleaned_result = {k: float(v) for k, v in result.items()}
    return cleaned_result