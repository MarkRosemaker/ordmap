# Roadmap

- **A faster `Set`:** each call looks at every entry to find the end, so building a map of
  10,000 entries takes some half a second. A function that adds many entries at once, or a
  map that remembers its end, would need one step per entry.
