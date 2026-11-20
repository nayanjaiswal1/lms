The volume `pv-keep` (reclaim policy `Retain`, class `archive`, label `data=precious`) is bound to the claim `archive-claim` in the namespace `storage`. Someone is about to delete that claim, and the data on the disk must survive and be handed to a new claim.

Delete `archive-claim`, look at the state of `pv-keep`, then make the **same** volume available again and bind it to a new claim `restored` (`1Gi`, `ReadWriteOnce`, class `archive`) in `storage`. Do not delete or recreate the PersistentVolume.
