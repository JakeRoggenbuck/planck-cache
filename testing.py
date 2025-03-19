import requests


class PlanckCache:
    base_url = "http://localhost:8080"

    @classmethod
    def set_key(cls, key: str, value: str):
        url = f"{cls.base_url}/set/{key}/{value}"
        response = requests.get(url)

        return response.json()

    @classmethod
    def get_key(cls, key: str):
        url = f"{cls.base_url}/get/{key}"
        response = requests.get(url)

        return response.json()


if __name__ == "__main__":
    print(PlanckCache.set_key("name", "Jake"))

    print(PlanckCache.get_key("name"))

    for x in range(8):
        PlanckCache.set_key(str(x), str(x ** x))

    for _ in range(10):
        for x in range(4):
            print(PlanckCache.get_key(str(x)))

    for x in range(8, 20):
        PlanckCache.set_key(str(x), str(x ** x))

    for x in range(20):
        print(PlanckCache.get_key(str(x)))
