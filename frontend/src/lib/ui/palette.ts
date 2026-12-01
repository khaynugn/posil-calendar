/** 새 칩에 차례로 주는 색상 각도. 먼저 만든 칩들끼리 색이 비슷하지 않게 멀리 떨어진 순서로 둔다. */
export const CHIP_HUES = [250, 150, 22, 295, 80, 200, 340, 50] as const;

/** 이미 있는 칩 수에 맞춰 다음 색을 고른다. */
export const nextChipHue = (existingCount: number): number => CHIP_HUES[existingCount % CHIP_HUES.length]!;
