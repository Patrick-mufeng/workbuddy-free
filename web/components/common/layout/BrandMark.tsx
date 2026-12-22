const RECTS = [
  [3, 1, 2, 1], [11, 1, 2, 1],
  [2, 2, 4, 1], [10, 2, 4, 1],
  [2, 3, 12, 1],
  [1, 4, 14, 3],
  [1, 7, 3, 2], [6, 7, 4, 2], [12, 7, 3, 2],
  [1, 9, 14, 1],
  [1, 10, 6, 1], [9, 10, 6, 1],
  [1, 11, 14, 1],
  [2, 12, 12, 1],
  [3, 13, 10, 1],
  [4, 14, 8, 1],
];

export function BrandMark({size = 34}: {size?: number}) {
  return (
    <span
      data-slot="brand-mark"
      className="grid shrink-0 place-items-center rounded-full bg-primary"
      style={{width: size, height: size}}
    >
      <svg
        viewBox="0 0 16 16"
        aria-hidden="true"
        className="fill-primary-foreground"
        style={{width: Math.round(size * 0.56), height: Math.round(size * 0.56)}}
      >
        {RECTS.map(([x, y, w, h], i) => (
          <rect key={i} x={x} y={y} width={w} height={h} />
        ))}
      </svg>
    </span>
  );
}
