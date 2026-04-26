from detoxify import Detoxify

# original, unbiased, multilingual
model = Detoxify('original')

results = model.predict("Fuck you shithead!") # test example

for label, score in results.items():
    print(f"{label.capitalize():<18}: {score:.6f}")
