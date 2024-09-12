import {
  ButtonIcon,
  Identifier,
  InputText,
  LoadingIndicator,
  SelectMultiple,
} from '@oolio-group/design-ui-react';
import styles from './SelectProducts.module.css';
import { EarnBy, EarningRule, PurchaseType } from '~/models';
import { Controller, useFieldArray, useFormContext } from 'react-hook-form';
import { capitalCase } from 'change-case';
import { useProducts } from '~/hooks/useProducts';

const COLUMN_WIDTH = '1fr 80px 34px';

interface Props {
  locations: Array<string>;
  orgId: string;
}

export default function SelectProducts({ orgId, locations }: Props) {
  const { control, setValue, getValues } = useFormContext<EarningRule>();
  const { fields, remove } = useFieldArray({
    control,
    name: 'payload.applicableItems',
  });
  const formData = getValues();

  const { data: allProducts, loading } = useProducts(locations, orgId);

  const purchaseType =
    formData.earnBy === EarnBy.PRODUCT_PURCHASE
      ? PurchaseType.PRODUCT
      : PurchaseType.CATEGORY;

  const handleSelectedProductChange = (
    selectedOptions: (string | number)[],
  ) => {
    const currentItems = fields;
    const newOptions = selectedOptions.map((option: string | number) => ({
      refId: option as string,
      pointsEarned: formData.pointsEarned || 0,
      type: PurchaseType.PRODUCT,
    }));
    const uniqueNewOptions = newOptions.filter(newOption => {
      return !currentItems.some(
        currentItem => currentItem.refId === newOption.refId,
      );
    });
    const updatedItems = [...currentItems, ...uniqueNewOptions];
    setValue('payload.applicableItems', updatedItems);
  };

  const handleDeleteItem = (index: number | number[] | undefined) => {
    remove(index);
  };

  const productName = (refId: string): string | undefined => {
    const foundProduct = allProducts.find(product => product.value === refId);
    return foundProduct ? foundProduct.label : 'Product Label';
  };

  const selectedProducts = fields.map(item => item.refId);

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
                  selectedOptions={selectedProducts}
                  onChange={handleSelectedProductChange}
                  containerStyles={styles.search}
                  data-test-id="select-earnable-items"
                />
              )}
            />
            <div
              className="tableHeader"
              style={{ gridTemplateColumns: COLUMN_WIDTH }}
            >
              <p className="tableHeaderText">{capitalCase(purchaseType)}</p>
              <p className="tableHeaderText" style={{ textAlign: 'center' }}>
                Points
              </p>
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
                  <Controller
                    name={`payload.applicableItems.${index}.pointsEarned`}
                    control={control}
                    render={({ field, fieldState }) => (
                      <InputText
                        {...field}
                        className={styles.inputPoints}
                        numericOnly
                        value={
                          isNaN(field?.value) ? '' : field.value?.toString()
                        }
                        placeholder="Enter points..."
                        onChange={e => {
                          field.onChange(parseInt(e.target.value));
                        }}
                        alignText="center"
                        maxLength={8}
                        errorMessage={fieldState.error?.message || ''}
                        floatingError
                      />
                    )}
                  />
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
