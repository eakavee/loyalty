import styles from './Instructions.module.css';
import { getEarningRule } from '@/actions/earning-rule';

interface Props {
  orgId: string;
}

export const Instructions: React.FC<Props> = async ({ orgId }) => {
  const earningRules = await getEarningRule(orgId);

  return (
    <section>
      <div className={styles.container}>
        <h3>Earn & Redeem Rewards</h3>
        {earningRules && earningRules.items.length > 0
          ? earningRules.items.map(rule => <p key={rule.id}>{rule.name}</p>)
          : null}
        {/* TODO: Navigate to organisation's ordering explore page. */}
        {/* <div>
          <h4>Order Online {`->`}</h4>
          <p>
            Enjoy the convenience of earning points when you order online. Log
            in with your phone number, make your purchase, and feel valued as
            your loyalty is rewarded.
          </p>
        </div> */}
        <div>
          <h4>Order In-Store</h4>
          <p>
            Earn points with every in-store purchase. Simply provide your phone
            number or scan your rewards card at the checkout, complete your
            transaction, and start earning rewards!
          </p>
        </div>
      </div>
    </section>
  );
};
