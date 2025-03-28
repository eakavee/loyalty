import {
  ActionFunction,
  type LoaderFunctionArgs,
  type MetaFunction,
} from 'react-router';
import {
  ShouldRevalidateFunction,
  useFetcher,
  useLoaderData,
  useRouteLoaderData,
} from 'react-router';
import { Controller, ControllerRenderProps, useForm } from 'react-hook-form';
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
  InputColor,
  InputMultiline,
  InputText,
  Message,
  ScreenFooter,
  Section,
  SelectImage,
  SelectMultiple,
  showNotification,
  ModalConfirmation,
  MessageToggle,
} from '@oolio-group/design-ui-react';
import { convertFileToBase64, transformData } from '~/utils/common';
import styles from '~/styles/admin.program.module.css';
import { generateDefaultProgram } from '~/utils/program';
import { useEffect, useRef, useState } from 'react';
import { ApiResponse, Status, type Location, type Program } from '~/models';
import type { loader as adminLoader } from './admin';
import { LOYALTY_MEMBER_APP_URL } from '~/config/config.server';

export const meta: MetaFunction = () => {
  return [{ title: 'Loyalty Settings' }];
};

export const shouldRevalidate: ShouldRevalidateFunction = ({
  actionResult,
  defaultShouldRevalidate,
  formMethod,
}) => {
  // Not call loader if action PUT gets bad request
  if (formMethod === 'PUT' && actionResult?.status === Status.BAD_REQUEST) {
    return false;
  }

  return defaultShouldRevalidate;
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
    const program = (await request.json()) as Program;
    result = await updateLoyaltyProgram(org.id, program);
  }

  return result;
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);

  const program = await getLoyaltyProgram(org.id);

  return { program, LOYALTY_MEMBER_APP_URL };
};

const schema = yup.object({
  name: yup.string().required(),
  brandColor: yup
    .string()
    .optional()
    .nullable()
    .matches(/(^#[a-f0-9]{6}$)|(^$)/i, 'Must be a valid color'),
  logo: yup.string().optional().nullable(),
  description: yup.string().nullable().optional(),
  singularTerm: yup.string().required(),
  pluralTerm: yup.string().required(),
  pageSlug: yup
    .string()
    .optional()
    .nullable()
    .matches(
      /(^[a-z0-9]+(?:-[a-z0-9]+)*$)|(^$)/,
      'Must be a valid slug (lowercase letters, numbers, and hyphens)',
    ),
  enabled: yup.boolean(),
});

export default function ProgramSettings() {
  const { program, LOYALTY_MEMBER_APP_URL } = useLoaderData<typeof loader>();
  const { data, ...fetcher } = useFetcher();
  const { handleSubmit, control, formState, reset } = useForm<Program>({
    defaultValues: program as Program,
    resolver: yupResolver(schema),
    mode: 'all',
  });
  const formRef = useRef<HTMLFormElement>(null);
  const [message, setMessage] = useState<string>('');
  const [showConfirmationModal, setShowConfirmationModal] = useState(false);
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
  useEffect(() => {
    if ((data as ApiResponse)?.status === Status.BAD_REQUEST) {
      showNotification({
        message: (data as ApiResponse)?.message,
        type: 'toast',
        style: 'negative',
      });
    } else if (
      message &&
      (data === null || (data && !(data as ApiResponse)?.status))
    ) {
      showNotification({
        message: message,
        type: 'toast',
        style: 'positive',
      });
      setMessage('');
    }
  }, [data, message]);

  const onUpdateProgram = (data: Program) => {
    if (!formState.dirtyFields.logo) {
      // only send logo if it is updated (dirty)
      delete data.logo;
    }
    fetcher.submit(data, { method: 'PUT', encType: 'application/json' });
    if (fetcher.state === 'idle') {
      setMessage('Program updated successfully!');
    }
  };

  useEffect(() => {
    // call reset to change useForm.defaultValues
    reset(program as Program);
  }, [program, reset]);

  const onChangeLogo = (field: ControllerRenderProps<Program, 'logo'>) => {
    return async (e: React.ChangeEvent<HTMLInputElement>) => {
      const files = e.target.files;
      if (files?.length) {
        const file = files[0];
        const base64 = await convertFileToBase64(file);

        field.onChange(base64);
      }
    };
  };

  return (
    <Layout
      data-test-id="layout-program-settings"
      title="Program Settings"
      footer={
        <ScreenFooter
          rhs={
            <ButtonText
              label="Save"
              buttonStyle="positive"
              type="button"
              loading={fetcher.state !== 'idle'}
              disabled={!formState.isValid}
              data-test-id="btn-program-save"
              onClick={() => formRef.current?.requestSubmit()}
            />
          }
        />
      }
    >
      {program == null ? (
        <Section
          data-test-id="empty-section-program-settings"
          id="empty-section"
        >
          <fetcher.Form method="POST" className={styles.emptyProgram}>
            <p data-test-id="text-inactive-program">
              Looks like you don&apos;t have an active Loyalty Program running.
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
          <Section data-test-id="main-section-program" id="main-section">
            <form onSubmit={handleSubmit(onUpdateProgram)} ref={formRef}>
              <div className={`${styles.logoContainer} formRow`}>
                <Controller
                  name="logo"
                  control={control}
                  render={({ field }) => (
                    <SelectImage
                      id="input-logo"
                      initials={program.name}
                      size={{ width: 100, height: 100 }}
                      type="avatar"
                      value={field.value}
                      onInput={onChangeLogo(field)}
                      onRemove={() => field.onChange('')}
                    />
                  )}
                />
                <Message
                  id="logo-recommendation"
                  message="We recommend an image size of at least 256x256."
                  type="neutral"
                  containerStyles={styles.logoMsg}
                />
              </div>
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
                <Controller
                  name="brandColor"
                  control={control}
                  render={({ field, fieldState }) => (
                    <InputColor
                      {...field}
                      id="input-brand-color"
                      title="Brand Color"
                      errorMessage={fieldState.error?.message}
                      containerStyles="inputHalf"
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
                      lines={3}
                      maxLength={200}
                    />
                  )}
                />
              </div>
              <div className="formRow" data-test-id="row-enrollment-page-slug">
                <Controller
                  name="pageSlug"
                  control={control}
                  render={({ field, fieldState }) => (
                    <InputText
                      {...field}
                      label={`${LOYALTY_MEMBER_APP_URL.replace(
                        /^https?:\/\//,
                        '',
                      )}/`}
                      title="Enrollment Page Slug"
                      copyText={`${LOYALTY_MEMBER_APP_URL}/${
                        field.value || ''
                      }`}
                      errorMessage={fieldState.error?.message}
                      containerStyles="inputFluid"
                      placeholder="Enter page slug..."
                      value={field.value || ''}
                      data-test-id="input-description"
                    />
                  )}
                />
              </div>
              <div className="formRow" data-test-id="row-enrollment-page-slug">
                <Controller
                  name="enabled"
                  control={control}
                  render={({ field }) => (
                    <MessageToggle
                      {...field}
                      message={
                        program.enabled
                          ? 'Program is currently active - toggle switch to deactivate'
                          : 'Program is currently inactive - toggle switch to activate'
                      }
                      containerStyles="inputFluid"
                      toggled={program.enabled ? true : false}
                      type={program.enabled ? 'positive' : 'negative'}
                      icon={program.enabled ? 'active' : 'inactive'}
                      id="input-description"
                      onToggle={() => {
                        field.onChange(!field.value);
                        setShowConfirmationModal(prev => !prev);
                      }}
                    />
                  )}
                />
              </div>
              <ModalConfirmation
                id="program-toggle-modal"
                title={
                  program.enabled
                    ? 'Deactivate Loyalty Program'
                    : 'Activate Loyalty Program'
                }
                show={showConfirmationModal}
                type={program.enabled ? 'negative' : 'positive'}
                onDismiss={{
                  label: 'Dismiss',
                  action: () =>
                    setShowConfirmationModal(prevState => !prevState),
                }}
                message={
                  program.enabled
                    ? `Deactivating the Loyalty Program will stop your customers from earning points and rewards on future purchases, and any existing rewards will no longer be redeemable. This action may impact customer engagement. Are you sure that you want to deactivate this loyalty program?`
                    : `Activating the Loyalty Program will allow your customers to earn points and rewards on their purchases, increasing customer engagement and loyalty. This change will take effect immediately. Are you sure you want to activate this loyalty program?`
                }
                onConfirm={{
                  label: 'Confirm',
                  action: () => {
                    formRef.current?.requestSubmit();
                    setShowConfirmationModal(prev => !prev);
                  },
                }}
              />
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
