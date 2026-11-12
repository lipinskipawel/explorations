package com.github.lipinskipawel.leetcode.hash;

import org.assertj.core.api.WithAssertions;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;

import java.util.stream.Stream;

import static org.junit.jupiter.params.provider.Arguments.arguments;

class TwoSumSortedTest implements WithAssertions {

    private final TwoSumSorted twoSumSorted = new TwoSumSorted();

    private static Stream<Arguments> sums() {
        return Stream.of(
            arguments(new int[]{2, 7, 11, 15}, 9, new int[]{1, 2}),
            arguments(new int[]{2, 3, 4}, 6, new int[]{1, 3}),
            arguments(new int[]{-1, 0}, -1, new int[]{1, 2})
        );
    }

    @ParameterizedTest
    @MethodSource("sums")
    void test(int[] nums, int target, int[] expected) {
        var result = twoSumSorted.twoSum(nums, target);

        assertThat(result).isEqualTo(expected);
    }
}
