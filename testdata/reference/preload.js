// Makes Math.random deterministic so blob responses without an explicit seed
// or fill can be compared byte for byte. The Go test uses the same generator.
let state = 12345;
Math.random = () => {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0;
  return state / 4294967296;
};
