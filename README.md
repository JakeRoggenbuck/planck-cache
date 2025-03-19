# planck-cache

Simple and concurrent cache to improve performance of backend APIs written in Go.

## TOOD:
- Make a strategy pattern and configuration options to change cache eviction method
    - Remove anything that is used less than half (or 1/c) as much as the most used
    - Remove lowest half (or 1/c)
    - Keep the top n used in cache
    - Use a time bound system to remove oldest half (or 1/c)
    - Some combination of removing old and unused items

- Make large group of vars into a struct

- Don't use lock and unlock for cache metadata, just the cache
    - You can prepare and count items in the cache to clear without using a mutex
    - You can do any counting or data preperation concurrently and modify the cache after
