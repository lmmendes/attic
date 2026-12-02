export const MAX_ASSET_QUANTITY = 1_000_000
export const QUANTITY_VALIDATION_MESSAGE = 'Quantity must be a whole number from 0 to 1,000,000'

export function isValidAssetQuantity(quantity: unknown): quantity is number {
  return typeof quantity === 'number'
    && Number.isFinite(quantity)
    && Number.isInteger(quantity)
    && quantity >= 0
    && quantity <= MAX_ASSET_QUANTITY
}
