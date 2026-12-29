import 'package:flutter_test/flutter_test.dart';
import 'package:little_store_app/src/common/patterns/result_pattern.dart';
import 'package:little_store_app/src/common/patterns/state_pattern.dart';
import 'package:little_store_app/src/features/products/exceptions/product_exception.dart';
import 'package:little_store_app/src/features/products/models/product_model.dart';
import 'package:little_store_app/src/features/products/repositories/product_repository.dart';
import 'package:little_store_app/src/features/products/view_models/product_view_model.dart';
import 'package:mocktail/mocktail.dart';

class MockProductRepository extends Mock implements ProductRepository {}

void main() {
  group('ProductViewModel', () {
    late MockProductRepository repository;
    late ProductViewModelImpl viewModel;

    setUpAll(() {
      registerFallbackValue(
        SuccessResult<List<ProductModel>, ProductException>(value: []),
      );
      registerFallbackValue(
        ErrorResult<List<ProductModel>, ProductException>(
          error: ProductException('fallback'),
        ),
      );
    });

    setUp(() {
      repository = MockProductRepository();
      viewModel = ProductViewModelImpl(productRepository: repository);
    });

    tearDown(() {
      viewModel.dispose();
    });

    test('starts in InitialState', () {
      expect(
        viewModel.state,
        isA<InitialState<List<ProductModel>, ProductException>>(),
      );
    });

    test('loadProducts emits Loading then Success', () async {
      final now = DateTime(2026, 1, 1);
      final products = [
        ProductModel(
          id: 1,
          name: 'A',
          description: 'd',
          price: 10,
          createdAt: now,
          updatedAt: now,
        ),
      ];
      when(() => repository.findProducts(search: any(named: 'search')))
          .thenAnswer((_) async => SuccessResult(value: products));

      final states = <ProductsState>[];
      viewModel.addListener(() => states.add(viewModel.state));

      await viewModel.loadProducts();

      expect(states.length, 2);
      expect(
        states[0],
        isA<LoadingState<List<ProductModel>, ProductException>>(),
      );
      expect(
        states[1],
        isA<SuccessState<List<ProductModel>, ProductException>>(),
      );
    });

    test('loadProducts emits ErrorState on ErrorResult', () async {
      when(
        () => repository.findProducts(search: any(named: 'search')),
      ).thenAnswer((_) async => ErrorResult(error: ProductException('failed')));

      await viewModel.loadProducts();

      expect(
        viewModel.state,
        isA<ErrorState<List<ProductModel>, ProductException>>(),
      );
    });

    test('addToCart returns true when repository succeeds', () async {
      when(() => repository.addToCart(productId: any(named: 'productId')))
          .thenAnswer((_) async => const SuccessResult(value: null));

      final result = await viewModel.addToCart(42);

      expect(result, isTrue);
      verify(() => repository.addToCart(productId: 42)).called(1);
    });
  });
}
