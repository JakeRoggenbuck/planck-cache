class PlanckCache {
  base_url: string;

  constructor(base_url: string = 'http://localhost:8080') {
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

if (import.meta.main) {
  (async () => {
    const client = new PlanckCache();

    try {
      console.log(await client.setKey('name', 'Jake'));

      console.log(await client.getKey('name'));
    } catch (error) {
      console.error('Error:', error);
    }
  })();
}
