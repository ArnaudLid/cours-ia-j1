from functools import wraps

def memo(f):
    cache = {}
    @wraps(f)
    def g(*a):
        if a not in cache:
            cache[a] = f(*a)
        return cache[a]
    return g

@memo
def c(n, k):
    if k in (0, n):
        return 1
    return c(n - 1, k - 1) + c(n - 1, k)

print([c(6, k) for k in range(7)])
