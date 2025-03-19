# planck-cache

Simple and concurrent cache to improve performance of backend APIs written in Go.

PlanckCache is a concurrent cache Go package (`./plcache`) and batteries-included REST API that lets you use caching anywhere.

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://github.com/JakeRoggenbuck?tab=repositories&q=&type=&language=go&sort=stargazers)

## Features

**Concurrent**, **Fast**, and **Simple**

## Usage Example

### Python Example

This is how PlanckCache can be used in Python.

```py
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
```

Run this example:

```
cd python-examples
python3 example.py
```

```json
{'message': 'Value set successfully'}
{'key': 'name', 'value': 'Jake'}
```

### TypeScript Example

This is how PlanckCache can be used in TypeScript.

```ts
class PlanckCache {
    base_url: string;

    constructor(base_url: string = "http://localhost:8080") {
        this.base_url = base_url;
    }

    async setKey(key: string, value: string): Promise<any> {
        const url = `${this.base_url}/set/${key}/${value}`;
        const response = await fetch(url);

        if (!response.ok) {
            throw new Error('Failed to set key-value pair');
        }

        return await response.json();
    }

    async getKey(key: string): Promise<any> {
        const url = `${this.base_url}/get/${key}`;
        const response = await fetch(url);

        if (!response.ok) {
            throw new Error('Failed to get key-value pair');
        }

        return await response.json();
    }
}

(async () => {
    const client = new PlanckCache();

    try {
        console.log(await client.setKey("name", "Jake"));

        console.log(await client.getKey("name"));
    } catch (error) {
        console.error("Error:", error);
    }
})();
```

Run this example:

```
cd typescript-examples
deno run --allow-net main.ts
```

```json
{ message: "Value set successfully" }
{ key: "name", value: "Jake" }
```

## TODO:
- Make a strategy pattern and configuration options to change cache eviction method
    - Remove anything that is used less than half (or 1/c) as much as the most used
    - Remove lowest half (or 1/c)
    - Keep the top n used in cache
    - Use a time bound system to remove oldest half (or 1/c)
    - Some combination of removing old and unused items

- Make large group of vars into a struct

- Don't use lock and unlock for cache metadata, just the cache
    - You can prepare and count items in the cache to clear without using a mutex
    - You can do any counting or data preparation concurrently and modify the cache after

## Ideas

Can we have a set in Python that keeps track of the things that exist in the Go cache? This was we can first check if an item exists in the cache, then if it does exist, we can retrieve it from the cache. This would then be much faster than requesting data from the backend and the backend using the cache. We would need to ensure that the Python set is one to one with the actual contents of the cache.

We would then update this Python set every time we set a new item.

However, that would only be better if you do multiple requests from the same client. We should also try to make it faster for any (even the first) call from the client.

The other way to do this, is to call both APIs (cache and real source) and see which responds faster and use the faster one to respond.

Note: swap out Python for whichever language you plan to use the PlanckCache in. Here Python just means the language you are writing the end consumer code in.

## Future Considerations
- If you have to use Python, it might make sense to have a really fast concurrent Go cache API but if you write it in Go anyway, it might make sense to have a Go cache library instead to add to your server.

Because of this, I put the Cache stuff in `./plcache/plcache.go` and the route in `./main.go`
