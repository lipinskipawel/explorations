package com.github.lipinskipawel.leetcode.hash;

import java.util.HashMap;

// 167
// https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/description/
public class TwoSumSorted {

    public int[] twoSum(int[] numbers, int target) {
        var map = new HashMap<Integer, Integer>();

        for (int i = 0; i < numbers.length; i++) {
            var current = numbers[i];
            var diff = target - current;

            if (map.containsKey(diff)) {
                return new int[]{map.get(diff), i + 1};
            }
            map.put(current, i + 1);
        }
        throw new IllegalArgumentException("solution must exists");
    }
}
