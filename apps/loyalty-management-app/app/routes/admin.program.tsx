import {
  ActionFunction,
  type LoaderFunctionArgs,
  type MetaFunction,
} from '@remix-run/node';
import {
  useFetcher,
  useLoaderData,
  useRouteLoaderData,
} from '@remix-run/react';
import { Controller, useForm } from 'react-hook-form';
import Layout from '~/components/Layout/AdminLayout';
import { processAuth } from '~/services/authentication.server';
import {
  createLoyaltyProgram,
  getLoyaltyProgram,
  updateLoyaltyProgram,
} from '~/services/program.server';
import { yupResolver } from '@hookform/resolvers/yup';
import * as yup from 'yup';
import {
  ButtonText,
  InputMultiline,
  InputText,
  ScreenFooter,
  Section,
  SelectMultiple,
  showNotification,
} from '@oolio-group/design-ui-react';
import {
  transformData
} from '~/utils/common';
import styles from '~/styles/admin.program.module.css';
import { generateDefaultProgram } from '~/utils/program';
import { useEffect } from 'react';
import type { Location, Program } from '~/models';
import type { loader as adminLoader } from './admin';

export const meta: MetaFunction = () => {
  return [{ title: 'Loyalty Settings' }];
};

export const action: ActionFunction = async ({ request }) => {
  const { org } = await processAuth(request);
  let result: Program | null = null;

  if (request.method === 'POST') {
    // program creation
    const defaultProgram = generateDefaultProgram();
    result = await createLoyaltyProgram(org.id, defaultProgram);
  } else if (request.method === 'PUT') {
    // program update
    const body = await request.formData();
    const program = JSON.parse(body.get('json') as string) as Program;
    result = await updateLoyaltyProgram(org.id, program);
  }

  return result;
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);

  const program = await getLoyaltyProgram(org.id);

  return { program };
};

const schema = yup.object({
  name: yup.string().required(),
  description: yup.string().nullable().optional(),
  singularTerm: yup.string().required(),
  pluralTerm: yup.string().required(),
  enabled: yup.boolean(),
});

export default function ProgramSettings() {
  const { program } = useLoaderData<typeof loader>();
  const fetcher = useFetcher();
  const { handleSubmit, control, formState, reset } = useForm<Program>({
    defaultValues: program as Program,
    resolver: yupResolver(schema),
    mode: 'all',
  });
  const locations = useRouteLoaderData<typeof adminLoader>('routes/admin')
    ?.locations as Location[];

  const transformedLocationData = transformData(
    locations,
    'name',
    'posLocationId',
  );

  const selectedLocations = transformedLocationData.map(
    location => location.value,
  );

  const onUpdateProgram = (data: Program) => {
    const formData = new FormData();
    formData.append('json', JSON.stringify(data));
    fetcher.submit(formData, { method: 'PUT' });
    showNotification({
      message: 'Program updated successfully',
      type: 'toast',
      style: 'positive',
    });
  };

  useEffect(() => {
    // call reset to change useForm.defaultValues
    reset(program as Program);
  }, [program, reset]);

  return (
    <Layout data-test-id="layout-program-settings" title="Program Settings">
      {program == null ? (
        <Section
          data-test-id="empty-section-program-settings"
          id="empty-section"
        >
          <fetcher.Form method="POST" className={styles.emptyProgram}>
            <p data-test-id="text-inactive-program">
              Looks like you don't have an active Loyalty Program running.
              <br />
              Click the button below to start setting up your Loyalty
            </p>
            <ButtonText
              label="Start Using Loyalty"
              type="submit"
              loading={fetcher.state !== 'idle'}
              data-test-id="btn-enrollment"
            />
          </fetcher.Form>
        </Section>
      ) : (
        <>
          <Section
            data-test-id="main-section-program"
            id="main-section"
            title="Details"
          >
            <form onSubmit={handleSubmit(onUpdateProgram)}>
              <div data-test-id="input-program-name" className="formRow">
                <Controller
                  name="name"
                  control={control}
                  render={({ field, fieldState }) => (
                    <InputText
                      {...field}
                      title="Name"
                      errorMessage={fieldState.error?.message}
                      containerStyles="inputHalf"
                      placeholder="Enter name..."
                    />
                  )}
                />
              </div>
              <div className="formRow" data-test-id="row-terms">
                <Controller
                  name="singularTerm"
                  control={control}
                  render={({ field, fieldState }) => (
                    <InputText
                      {...field}
                      title="Points Alias (Singular)"
                      errorMessage={fieldState.error?.message}
                      containerStyles="inputHalf"
                      placeholder="Enter alias..."
                      data-test-id="input-singular-term"
                    />
                  )}
                />
                <Controller
                  name="pluralTerm"
                  control={control}
                  render={({ field, fieldState }) => (
                    <InputText
                      {...field}
                      title="Points Alias (Plural)"
                      errorMessage={fieldState.error?.message}
                      containerStyles="inputHalf"
                      placeholder="Enter alias..."
                      data-test-id="input-plural-term"
                    />
                  )}
                />
              </div>
              <div className="formRow" data-test-id="row-description">
                <Controller
                  name="description"
                  control={control}
                  render={({ field, fieldState }) => (
                    <InputMultiline
                      {...field}
                      title="Description"
                      errorMessage={fieldState.error?.message}
                      containerStyles="inputFluid"
                      placeholder="Enter description..."
                      value={field.value || ''}
                      data-test-id="input-description"
                    />
                  )}
                />
              </div>
              <div data-test-id="dock" className={styles.dock}>
                <ScreenFooter
                  rhs={
                    <ButtonText
                      label="Save"
                      buttonStyle="positive"
                      type="submit"
                      loading={fetcher.state !== 'idle'}
                      disabled={!formState.isValid}
                      data-test-id="btn-program-save"
                    />
                  }
                />
              </div>
            </form>
          </Section>
          <Section id="connections" title="Connections">
            <SelectMultiple
              id="stores"
              title="Stores"
              containerStyles="inputFluid"
              selectedOptions={selectedLocations || []}
              options={transformedLocationData}
              disabled
            />
          </Section>
        </>
      )}
    </Layout>
  );
}
