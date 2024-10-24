import {
  Controller,
  ControllerRenderProps,
  useFieldArray,
  useFormContext,
} from 'react-hook-form';
import { RedemptionType, RewardRule, RewardType } from '~/models';
import styles from '../EarningRule/SelectProducts.module.css';
import {
  SelectMultiple,
  Identifier,
  ButtonIcon,
  LoadingIndicator,
} from '@oolio-group/design-ui-react';
import { capitalCase } from 'change-case';
import { redemptionTypeMap } from '~/constants/rewardRule';
import { useProducts } from '~/hooks/useProducts';

const COLUMN_WIDTH = '1fr 34px';

interface Props {
  orgId: string;
  locations: Array<string>;
  isEventBased: boolean;
}

export default function SelectProducts({
  orgId,
  locations,
  isEventBased,
}: Props) {
  const { control, getValues } = useFormContext<RewardRule>();
  const { fields, remove, replace } = useFieldArray({
    control,
    name: 'payload.applicableItems',
  });
  const formData = getValues();

  const { data: allProducts, loading } = useProducts(locations, orgId);

  const purchaseType =
    formData.rewardType === RewardType.DISCOUNT_PRODUCT
      ? RedemptionType.PRODUCT
      : RedemptionType.CATEGORY;

  const redemptionType: string = redemptionTypeMap[formData.rewardType];

  const handleDeleteItem = (index: number | number[] | undefined) => {
    remove(index);
  };
  const productName = (refId: string): string | undefined => {
    const foundProduct = allProducts.find(product => product.value === refId);
    return foundProduct ? foundProduct.label : 'Product Label';
  };

  const selectProductHandler = (
    field: ControllerRenderProps<RewardRule, 'payload.applicableItems'>,
    e: (string | number)[],
  ) => {
    field.onChange(
      e.map(item => ({
        refId: item,
        type: RedemptionType.PRODUCT,
      })),
    );
    replace(
      e.map(item => ({
        refId: item.toString(),
        type: RedemptionType.PRODUCT,
      })),
    );
  };

  return (
    <>
      {loading ? (
        <div className={styles.empty}>
          <LoadingIndicator />
        </div>
      ) : (
        <form>
          <div className={styles.container}>
            <Controller
              name="payload.applicableItems"
              control={control}
              render={({ field }) => (
                <SelectMultiple
                  {...field}
                  id="select-single"
                  options={allProducts}
                  placeholder="Search products by name to add..."
                  selectedOptions={field?.value?.map(item => item.refId)}
                  onChange={e => {
                    selectProductHandler(field, e);
                  }}
                  containerStyles={styles.search}
                  data-test-id="select-earnable-items"
                />
              )}
            />
            <div
              className="tableHeader"
              style={{ gridTemplateColumns: COLUMN_WIDTH }}
            >
              <p className="tableHeaderText">{capitalCase(redemptionType)}</p>
              {!isEventBased && (
                <p className="tableHeaderText" style={{ textAlign: 'center' }}>
                  Points
                </p>
              )}
              <p></p>
            </div>
            {fields?.length > 0 ? (
              fields.map((item, index) => (
                <div
                  className="tableRow"
                  style={{
                    gridTemplateColumns: COLUMN_WIDTH,
                    paddingRight: '12px',
                  }}
                  key={item.id}
                >
                  <div className={styles.entityName}>
                    <Identifier entity={purchaseType.toLowerCase()} />
                    <p>{productName(item.refId)}</p>
                  </div>
                  <ButtonIcon
                    icon="times"
                    buttonStyle="negativeLight"
                    size={34}
                    onClick={() => handleDeleteItem(index)}
                    data-test-id="btn-remove-item"
                  />
                </div>
              ))
            ) : (
              <div className={styles.empty}>
                <p>No products added.</p>
              </div>
            )}
          </div>
        </form>
      )}
    </>
  );
}
