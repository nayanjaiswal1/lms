Write to `/home/labuser/work/day-68/queries/q3-ratio.promql` an expression that returns, for each instance whose share of 500 responses is above 1% of its requests (over 5 minutes), that instance with the ratio as a number (0.02 = 2%). Instances at or below 1% must be absent from the result.


The checker evaluates your expression with the dataset's clock at two moments, `1748780400` (minute 20) and `1748782200` (minute 50), and compares the full result with the correct one.
